package convert

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/o3co/go.hocon"
)

// Encoder encodes structured data to a specific output format.
type Encoder interface {
	Encode(w io.Writer, data map[string]any) error
}

// FlagRegistrar allows an Encoder to register custom flags on the FlagSet.
type FlagRegistrar interface {
	RegisterFlags(fs *flag.FlagSet)
}

// Run parses HOCON input and encodes it using the given Encoder.
func Run(name string, enc Encoder, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)

	var outFile string
	var overwrite bool
	var validate bool
	var envFile string
	fs.StringVar(&outFile, "o", "", "output file path")
	fs.BoolVar(&overwrite, "overwrite", false, "overwrite existing output file")
	fs.BoolVar(&validate, "validate", false, "validate HOCON syntax only (no output)")
	fs.StringVar(&envFile, "env-file", "", "load environment variables from file")

	if fr, ok := enc.(FlagRegistrar); ok {
		fr.RegisterFlags(fs)
	}

	fs.Usage = func() { writeUsage(stdout, usageText(fs, name)) }

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if envFile != "" {
		if err := loadEnvFile(envFile); err != nil {
			return err
		}
	}

	cfg, err := parseInput(name, fs.Args(), stdin)
	if err != nil {
		return err
	}

	if validate {
		return nil
	}

	var m map[string]any
	if err := cfg.Unmarshal(&m); err != nil {
		return fmt.Errorf("unmarshaling config: %w", err)
	}

	write := func(w io.Writer) error { return enc.Encode(w, m) }
	if outFile == "" {
		if err := write(stdout); err != nil {
			return fmt.Errorf("encoding output: %w", err)
		}
		return nil
	}

	return writeOutputFile(outFile, overwrite, write)
}

// writeOutputFile writes into a temp file in the destination directory and
// renames it into place, so a failed write never corrupts an existing file.
// The write closure produces the output — an encoder for forward conversion, a
// rendered HOCON string for reverse.
func writeOutputFile(path string, overwrite bool, write func(io.Writer) error) (err error) {
	if !overwrite {
		if _, statErr := os.Stat(path); statErr == nil {
			return fmt.Errorf("output file %s already exists (use -overwrite to replace)", path)
		}
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp*")
	if err != nil {
		return fmt.Errorf("creating temp output file: %w", err)
	}
	defer func() {
		if err != nil {
			// Best effort: err already holds the failure to report.
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if err = write(tmp); err != nil {
		// Neutral wording: write produces the output for either direction (an
		// encoder for forward, a rendered string for reverse), so this is not
		// necessarily an encoding failure.
		return fmt.Errorf("writing output: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}
	if err = os.Chmod(tmp.Name(), 0644); err != nil {
		return fmt.Errorf("setting output file permissions: %w", err)
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("renaming output file into place: %w", err)
	}
	return nil
}

func loadEnvFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading env file %s: %w", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// direnv / dotenv files commonly write `export KEY=value`
		if rest, found := strings.CutPrefix(line, "export "); found {
			line = strings.TrimSpace(rest)
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("malformed line in env file %s: %q", path, line)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		// Strip surrounding quotes
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("setting env var %s: %w", key, err)
			}
		}
	}
	return nil
}

func parseInput(name string, args []string, stdin io.Reader) (*hocon.Config, error) {
	switch len(args) {
	case 0:
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("reading stdin: %w", err)
		}
		cfg, err := hocon.ParseString(string(data))
		if err != nil {
			return nil, fmt.Errorf("parsing HOCON: %w", err)
		}
		return cfg, nil

	case 1:
		cfg, err := hocon.ParseFile(args[0])
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", args[0], err)
		}
		return cfg, nil

	default:
		configs := make([]*hocon.Config, len(args))
		for i, path := range args {
			cfg, err := hocon.ParseFile(path)
			if err != nil {
				return nil, fmt.Errorf("parsing %s: %w", path, err)
			}
			configs[i] = cfg
		}
		merged := configs[len(configs)-1]
		for i := len(configs) - 2; i >= 0; i-- {
			merged = merged.WithFallback(configs[i])
		}
		return merged, nil
	}
}

func usageText(fs *flag.FlagSet, name string) string {
	return fmt.Sprintf(`Usage: %s [OPTIONS] [FILE...]

Convert HOCON to %s.

If no FILE is given, reads from stdin.
If multiple FILEs are given, they are merged (last file takes precedence).

Options:
%s`, name, formatName(name), flagDefaults(fs))
}

// flagDefaults returns what fs.PrintDefaults prints.
func flagDefaults(fs *flag.FlagSet) string {
	var b strings.Builder
	origOut := fs.Output()
	fs.SetOutput(&b)
	fs.PrintDefaults()
	fs.SetOutput(origOut)
	return b.String()
}

// writeUsage writes help text. flag calls Usage without taking an error back,
// so a failed write has nowhere to be reported.
func writeUsage(w io.Writer, text string) {
	_, _ = io.WriteString(w, text)
}

func formatName(name string) string {
	format, found := strings.CutPrefix(name, "hocon2")
	if !found {
		return "the target format"
	}
	switch format {
	case "json":
		return "JSON"
	case "yaml":
		return "YAML"
	case "toml":
		return "TOML"
	case "properties":
		return "Properties"
	}
	return "the target format"
}
