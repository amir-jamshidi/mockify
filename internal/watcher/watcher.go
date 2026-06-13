package watcher

import (
	"fmt"
	"mockify/internal/config"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/fsnotify/fsnotify"
)

type OnReloadFn func(cfg *config.Config)

func Watch(configPath string, onReload OnReloadFn) error {
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return fmt.Errorf("could not resolve config path: %w", err)
	}

	watchDir := filepath.Dir(absPath)
	watchName := filepath.Base(absPath)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("could not create watcher: %w", err)
	}

	if err := watcher.Add(watchDir); err != nil {
		return fmt.Errorf("could not watch config directory: %w", err)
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
				if filepath.Base(event.Name) != watchName {
					continue
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Rename) {
					newCfg, err := config.Load(absPath)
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
