package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type kubeConfig struct {
	Contexts []namedContext `yaml:"contexts"`
}

type namedContext struct {
	Name string `yaml:"name"`
}

func main() {
	listFlag := flag.Bool("list", false, "List available kubeconfig files")
	flag.BoolVar(listFlag, "l", false, "List available kubeconfig files (shorthand)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  gokube --list          List kubeconfig files found in ~/.kube\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  gokube <name>          Switch to kubeconfig named <name>\n")
	}

	flag.Parse()

	if *listFlag {
		if err := listConfigs(); err != nil {
			exitErr(err)
		}
		return
	}

	if flag.NArg() == 0 {
		flag.Usage()
		return
	}

	name := flag.Arg(0)
	if err := switchConfig(name); err != nil {
		exitErr(err)
	}
}

func listConfigs() error {
	kubeDir, err := kubeDir()
	if err != nil {
		return err
	}

	matches, err := filepath.Glob(filepath.Join(kubeDir, "config.*"))
	if err != nil {
		return err
	}

	if len(matches) == 0 {
		return errors.New("no kubeconfig files found matching ~/.kube/config.*")
	}

	sort.Strings(matches)

	for _, path := range matches {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}

		base := filepath.Base(path)
		name := strings.TrimPrefix(base, "config.")
		contexts, err := readContexts(path)
		if err != nil {
			return fmt.Errorf("reading contexts from %s: %w", path, err)
		}

		contextText := "no contexts found"
		if len(contexts) > 0 {
			contextText = strings.Join(contexts, ", ")
		}

		fmt.Printf("%-12s (%s)\n", name, contextText)
	}

	return nil
}

func switchConfig(name string) error {
	kubeDir, err := kubeDir()
	if err != nil {
		return err
	}

	src := filepath.Join(kubeDir, "config."+name)
	if _, err := os.Stat(src); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("kubeconfig %q not found at %s", name, src)
		}
		return fmt.Errorf("checking source kubeconfig: %w", err)
	}

	dest := filepath.Join(kubeDir, "config")
	if err := copyFile(src, dest); err != nil {
		return fmt.Errorf("copying kubeconfig to default location: %w", err)
	}

	_ = os.Setenv("KUBECONFIG", dest)

	green := "\033[32m"
	reset := "\033[0m"
	fmt.Printf("%sKubeconfig set to %s: %s%s\n", green, name, src, reset)
	// fmt.Printf("Export for current shell: export KUBECONFIG=%s\n", dest)

	return nil
}

func readContexts(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg kubeConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	names := make([]string, 0, len(cfg.Contexts))
	for _, ctx := range cfg.Contexts {
		if ctx.Name != "" {
			names = append(names, ctx.Name)
		}
	}

	return names, nil
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}

	if err := out.Close(); err != nil {
		return err
	}

	if info, err := in.Stat(); err == nil {
		_ = os.Chmod(dest, info.Mode())
	}

	return nil
}

func kubeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".kube"), nil
}

func exitErr(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
