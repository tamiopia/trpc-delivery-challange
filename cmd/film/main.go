package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"the-lions-share/internal/config"
	"the-lions-share/internal/costs"
	"the-lions-share/internal/pipeline"
	"the-lions-share/internal/smoke"
)

func main() {
	_ = config.LoadEnv(".env")

	opts := pipeline.Options{}
	var runCosts bool
	var runSmoke bool

	flag.BoolVar(&opts.RadioCut, "radio-cut", false, "stop after the narration-only prototype")
	flag.StringVar(&opts.Only, "only", "", "run a single stage (validate, script, narration, radio-cut, keyframes, music, video, shots, film)")
	flag.StringVar(&opts.Shot, "shot", "", "limit generation to one shot, e.g. shot_03")
	flag.StringVar(&opts.Lang, "lang", "", "narration language to build (default: storyboard narration language)")
	flag.StringVar(&opts.Aspect, "aspect", "", "build one aspect ratio only (9:16 or 16:9)")
	flag.BoolVar(&opts.OneTake, "one-take", false, "record all changed shots in one speech request and split at pauses")
	flag.BoolVar(&opts.WaitForQuota, "wait-for-quota", false, "when a free allowance runs out, wait as long as the provider asks and continue")
	flag.BoolVar(&opts.Collect, "collect", false, "do not start a new GPU job; collect the output of the one already pushed")
	flag.BoolVar(&opts.Force, "force", false, "ignore the cache for the stages that run")
	flag.StringVar(&opts.StoryboardPath, "storyboard", "storyboard.json", "path to storyboard.json")
	flag.StringVar(&opts.SchemaPath, "schema", "schema/storyboard.schema.json", "path to storyboard.schema.json")
	flag.StringVar(&opts.OutputsDir, "outputs", "outputs", "path to outputs directory")
	flag.StringVar(&opts.RunsLogPath, "runs-log", "runs.jsonl", "path to runs.jsonl log")

	flag.BoolVar(&runCosts, "costs", false, "generate COSTS.md from runs.jsonl")
	flag.BoolVar(&runSmoke, "smoke", false, "run provider connectivity smoke test")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of film:\n")
		fmt.Fprintf(os.Stderr, "  film [flags]\n\n")
		fmt.Fprintf(os.Stderr, "Regenerate the film from storyboard.json.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Fprintln(os.Stderr, "\noperation canceled by user")
		cancel()
	}()

	if runCosts {
		if err := costs.WriteCostsFile(opts.RunsLogPath, opts.OutputsDir, "COSTS.md"); err != nil {
			fmt.Fprintf(os.Stderr, "error generating COSTS.md: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("COSTS.md written successfully")
		return
	}

	if runSmoke {
		if err := smoke.Run(ctx, opts.OutputsDir, opts.RunsLogPath); err != nil {
			fmt.Fprintf(os.Stderr, "error running smoke tests: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := pipeline.Run(ctx, opts); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
