package resource

import (
	"fmt"
	"path"

	"github.com/gp-system/mta-sa/protocol"
)

func appendEmbeddedMap(parent *Resource, manifest string) error {
	child, err := loadManifest(manifest)
	if err != nil {
		return err
	}
	if child.Info.Type != "map" || len(child.Maps) != 1 {
		return fmt.Errorf("%s: embedded map requires info type=map and exactly one map declaration", manifest)
	}
	seen := make(map[string]bool)
	for _, file := range parent.Files {
		seen[file.Name] = true
	}
	add := func(file File) error {
		file.Name = path.Join("maps", child.Name, file.Name)
		if seen[file.Name] {
			return fmt.Errorf("%s: duplicate embedded map file %q", manifest, file.Name)
		}
		if !file.AutoDownload {
			return fmt.Errorf("%s: embedded map file %q requires automatic download", manifest, file.Name)
		}
		seen[file.Name] = true
		file.Type = protocol.ResourceFileClientFile
		parent.Files = append(parent.Files, file)
		return nil
	}
	for _, file := range child.Files {
		if err := add(file); err != nil {
			return err
		}
	}
	for _, item := range child.Maps {
		file, err := fingerprint(item.Name, item.Path, protocol.ResourceFileClientFile, true)
		if err != nil {
			return err
		}
		if err := add(file); err != nil {
			return err
		}
	}
	parent.Warnings = append(parent.Warnings, child.Warnings...)
	parent.EmbeddedMaps = append(parent.EmbeddedMaps, child)
	return nil
}
