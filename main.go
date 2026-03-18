package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"
)

var (
	appName         = flag.String("a", "myapp", "App name (used in config path like ~/.myapp)")
	envPrefix       = flag.String("p", "", "Environment variable prefix (e.g., MYAPP). If empty, app name in uppercase is used.")
	output          = flag.String("o", "cmd/config_viper.go", "Output path for generated code")
	useHomeDir      = flag.Bool("uhd", false, "(use-home-dir) Whether to load config from home directory (~/.appname)")
	replacePairsStr = flag.String("r", "-,_", "Replacement pairs for env vars (e.g., '-,_' -> replace '-' with '_')")
)

const usageText = `Generate Cobra config initialization code for Viper integration.

Usage:
  vinit [flags]

Flags:
`

func main() {
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), usageText)
		flag.PrintDefaults()
	}
	flag.Parse()

	// Parse replace pairs
	var replacePairs []string
	if *replacePairsStr != "" {
		parts := strings.SplitSeq(*replacePairsStr, ",")
		for p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				replacePairs = append(replacePairs, p)
			}
		}
	}
	if len(replacePairs)%2 != 0 {
		log.Fatal("Error: Replacement pairs must contain even number of elements")
	}

	if *envPrefix == "" {
		*envPrefix = strings.ToUpper(*appName)
	}

	args := "vinit"
	for i := 1; i < len(os.Args); i++ {
		args += " " + os.Args[i]
	}

	data := struct {
		Args            string
		AppName         string
		EnvPrefix       string
		ReplaceStrPairs []string
		UseHomeDir      bool
	}{
		Args:            args,
		AppName:         *appName,
		EnvPrefix:       *envPrefix,
		ReplaceStrPairs: replacePairs,
		UseHomeDir:      *useHomeDir,
	}

	tmpl := template.Must(template.New("vinit").Parse(vinitTemplate))

	outFile, err := os.Create(*output)
	if err != nil {
		log.Fatalf("Failed to create output file %s: %v", *output, err)
	}
	defer outFile.Close()

	if err := tmpl.Execute(outFile, data); err != nil {
		log.Fatalf("Template execution failed: %v", err)
	}

	log.Printf("Generated %s for app '%s' with env prefix '%s'\n", *output, *appName, *envPrefix)
}
