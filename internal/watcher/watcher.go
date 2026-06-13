package watcher

import (
	"fmt"
	"mockify/internal/config"

	"github.com/fatih/color"
	"github.com/fsnotify/fsnotify"
)

type OnReloadFn func(cfg *config.Config)

func Watch(configPath string, onReload OnReloadFn) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("could not create watcher: %w", err)
	}

	if err := watcher.Add(configPath); err != nil {
		return fmt.Errorf("could not watch file: %w", err)
	}

	gray := color.New(color.FgHiBlack).SprintFunc()
	fmt.Printf("  %s watching config for changes...\n\n", gray("◦"))

	go func() {
		defer watcher.Close()
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
					newCfg, err := config.Load(configPath)
					if err != nil {
						color.New(color.FgHiRed).Printf("  ✗ reload failed: %v\n", err)
						continue
					}
					if err := config.Validate(newCfg); err != nil {
						color.New(color.FgHiRed).Printf("  ✗ config invalid: %v\n", err)
						continue
					}
					onReload(newCfg)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				fmt.Printf("  [watcher error] %v\n", err)
			}
		}
	}()

	return nil
}
