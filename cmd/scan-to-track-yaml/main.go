// Package main scans media and writes track metadata as YAML.
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/moongas-org/moongas-mediascan-go/internal/shared/cli"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/logging"
	media_file_scanner "github.com/moongas-org/moongas-mediascan-go/internal/shared/scanner/media_files"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types/media_file"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types/track"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/utils"
	"gopkg.in/yaml.v3"
)

func main() {
	logging.Init()
	cli.LogCurrentDir()

	overwriteMode, args, err := cli.ParseCommandArgs(os.Args, 1, 2)
	if err != nil {
		slog.Error("Invalid command-line arguments", "error", err)
		slog.Info("Usage: go run cmd/scan-to-track-yaml <config-yaml> [media-root] [--overwrite-existing|--overwrite-newer]")
		slog.Info("Example: go run cmd/scan-to-track-yaml mediascan-config.yml /path/to/root --overwrite-existing")
		os.Exit(1)
	}
	configYamlFilepath := args[0]
	mediaRootDir := ""
	if len(args) == 2 {
		mediaRootDir = args[1]
	}

	conf, err := cli.ResolveScanConfig(configYamlFilepath, mediaRootDir)
	if err != nil {
		slog.Error("Unable to resolve scan configuration", "error", err)
		os.Exit(1)
	}

	files := media_file_scanner.ScanFiles(conf)
	if err := writeTrackYAMLFiles(files, overwriteMode); err != nil {
		slog.Error("Unable to write track YAML files", "error", err)
		os.Exit(1)
	}
}

func writeTrackYAMLFiles(files []media_file.MediaFileData, overwriteMode cli.OverwriteMode) error {
	countCreated, countUpdated, countSkipped := 0, 0, 0
	for _, m := range files {
		if m.Path == nil || *m.Path == "" {
			return fmt.Errorf("media file is missing a path")
		}
		ext := filepath.Ext(*m.Path)
		trackYamlFilepath := filepath.Join(filepath.Dir(*m.Path), strings.TrimSuffix(filepath.Base(*m.Path), ext)+".yml")
		existing, err := os.ReadFile(trackYamlFilepath)
		if err == nil {
			shouldOverwrite, err := cli.ShouldOverwriteFile(trackYamlFilepath, *m.Path, overwriteMode)
			if err != nil {
				return fmt.Errorf("check whether %s should be overwritten: %w", trackYamlFilepath, err)
			}
			if !shouldOverwrite {
				updated, err := addMissingMediaFileData(trackYamlFilepath, existing, filepath.Base(*m.Path))
				if err != nil {
					return err
				}
				if updated {
					countUpdated++
				} else {
					countSkipped++
				}
				continue
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read track YAML %s: %w", trackYamlFilepath, err)
		}

		trackYaml := track.TrackYamlFile{
			TrackData: track.TrackData{
				Title:       *m.Title,
				Artist:      *m.Artist,
				AlbumArtist: *m.AlbumArtist,
				Album:       *m.Album,
				Genre:       *m.Genre,
				Year:        *m.Year,
			},
			MediaFileData: []media_file.MediaFileData{{Path: utils.Pointer(filepath.Base(*m.Path))}},
		}
		yamlData, err := yaml.Marshal(&trackYaml)
		if err != nil {
			return fmt.Errorf("marshal track YAML %s: %w", trackYamlFilepath, err)
		}
		if err := os.WriteFile(trackYamlFilepath, yamlData, 0o644); err != nil {
			return fmt.Errorf("write track YAML %s: %w", trackYamlFilepath, err)
		}
		slog.Debug("Created track YAML", "path", trackYamlFilepath)
		countCreated++
	}

	slog.Info("Scanned media files", "count", len(files))
	slog.Info("Created track YAML files", "count", countCreated)
	slog.Info("Updated track YAML files", "count", countUpdated)
	slog.Info("Skipped track YAML files", "count", countSkipped)
	return nil
}

func addMissingMediaFileData(path string, data []byte, mediaName string) (bool, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return false, fmt.Errorf("parse track YAML %s: %w", path, err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return false, fmt.Errorf("track YAML %s must be a mapping", path)
	}
	var decoded track.TrackYamlFile
	if err := doc.Decode(&decoded); err != nil {
		return false, fmt.Errorf("decode track YAML %s: %w", path, err)
	}
	root := doc.Content[0]
	var sequence *yaml.Node
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == "mediaFileData" {
			sequence = root.Content[i+1]
			break
		}
	}
	if sequence != nil && sequence.Tag != "!!null" && len(sequence.Content) > 0 {
		return false, nil
	}
	if sequence == nil {
		sequence = &yaml.Node{}
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "mediaFileData"}, sequence)
	}
	var entries yaml.Node
	if err := entries.Encode([]media_file.MediaFileData{{Path: &mediaName}}); err != nil {
		return false, fmt.Errorf("encode media file data for %s: %w", path, err)
	}
	*sequence = entries
	updated, err := yaml.Marshal(&doc)
	if err != nil {
		return false, fmt.Errorf("marshal track YAML %s: %w", path, err)
	}
	if err := os.WriteFile(path, updated, 0o644); err != nil {
		return false, fmt.Errorf("update track YAML %s: %w", path, err)
	}
	return true, nil
}
