package resource

import (
	"fmt"
	"path/filepath"
)

// LoadResource reads one immutable resource, without scanning siblings.
func LoadResource(directory string) (Resource, error) {
	r, err := loadManifest(filepath.Join(directory, "meta.xml"))
	if err != nil {
		return r, err
	}
	return r, nil
}

// WithResource creates a new catalog snapshot. Published catalogs are immutable.
func (c *Catalog) WithResource(r Resource) (*Catalog, error) {
	next := &Catalog{byName: map[string]*Resource{}, files: map[string]File{}}
	if c != nil {
		next.root = c.root
		next.resources = c.Resources()
	}
	for _, old := range next.resources {
		if old.Name == r.Name {
			return nil, fmt.Errorf("resource name already registered: %s", r.Name)
		}
	}
	r.Files = append([]File(nil), r.Files...)
	r.ClientScripts = append([]string(nil), r.ClientScripts...)
	r.ClientExports = append([]string(nil), r.ClientExports...)
	r.Maps = append([]MapFile(nil), r.Maps...)
	r.Settings = append([]ResourceSetting(nil), r.Settings...)
	r.Warnings = append([]string(nil), r.Warnings...)
	r.EmbeddedMaps = nil
	next.resources = append(next.resources, r)
	for i := range next.resources {
		p := &next.resources[i]
		next.byName[p.Name] = p
		for _, f := range p.Files {
			next.files[p.Name+"\x00"+f.Name] = f
		}
	}
	return next, nil
}
