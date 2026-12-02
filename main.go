package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"kowl/internal/kube"
	"kowl/internal/tui"
	appversion "kowl/internal/version"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
}

func run() error {
	showVersion := flag.Bool("version", false, "mostrar la versión de kowl")
	kubeconfig := flag.String("kubeconfig", "", "ruta al kubeconfig (por defecto $KUBECONFIG o ~/.kube/config)")
	cluster := flag.String("cluster", "", "cluster del kubeconfig a usar (por defecto el actual)")
	namespaces := flag.String("namespace", "", "namespace a listar (por defecto todos)")
	flag.StringVar(namespaces, "n", "", "alias de --namespace")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Uso: %s [flags]\n\nFlags\n -h, --help\n\tMuestra esta ayuda\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("kowl %s\n", appversion.Value)
		return nil
	}

	client, err := kube.NewClient(*kubeconfig, *cluster)
	if err != nil {
		return err
	}

	_, err = tea.NewProgram(tui.New(client, *namespaces), tea.WithAltScreen()).Run()
	return err
}
