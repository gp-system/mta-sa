// Package resource loads MTA client resources and exposes only files declared
// by their meta.xml manifests.
package resource

import (
	"crypto/md5"
	"encoding/xml"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gp-system/mta-sa/protocol"
)

type File struct {
	Name         string
	Path         string
	Type         byte
	CRC32        uint32
	MD5          [16]byte
	Size         uint64
	AutoDownload bool
}

type Resource struct {
	Name                  string
	Directory             string
	ManifestPath          string
	NetID                 uint16
	StartCounter          uint32
	RootElementID         protocol.ElementID
	DynamicRootElementID  protocol.ElementID
	MinServerVersion      string
	MinClientVersion      string
	OOP                   bool
	DownloadPriorityGroup int32
	Files                 []File
	Maps                  []MapFile
	ClientExports         []string
	Warnings              []string
	Info                  ResourceInfo
	Settings              []ResourceSetting
	ClientScripts         []string // Manifest order, before Files are sorted.
	EmbeddedMaps          []Resource
}

type ResourceInfo struct {
	Type   string `xml:"type,attr"`
	Name   string `xml:"name,attr"`
	Author string `xml:"author,attr"`
}

type ResourceSetting struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type MapFile struct {
	Name string
	Path string
}

func (r Resource) ProtocolResource() protocol.ResourceStart {
	files := make([]protocol.ResourceFile, 0, len(r.Files))
	for _, file := range r.Files {
		files = append(files, protocol.ResourceFile{
			Name:         file.Name,
			Type:         file.Type,
			CRC32:        file.CRC32,
			MD5:          file.MD5,
			Size:         file.Size,
			AutoDownload: file.AutoDownload,
		})
	}
	return protocol.ResourceStart{
		Name:                  r.Name,
		NetID:                 r.NetID,
		RootElementID:         r.RootElementID,
		DynamicRootElementID:  r.DynamicRootElementID,
		MinServerVersion:      r.MinServerVersion,
		MinClientVersion:      r.MinClientVersion,
		OOP:                   r.OOP,
		DownloadPriorityGroup: r.DownloadPriorityGroup,
		Files:                 files,
		ClientExports:         append([]string(nil), r.ClientExports...),
	}
}

type Catalog struct {
	root      string
	resources []Resource
	byName    map[string]*Resource
	files     map[string]File
}

func (c *Catalog) Root() string { return c.root }

func (c *Catalog) Resources() []Resource {
	result := make([]Resource, len(c.resources))
	copy(result, c.resources)
	return result
}

func (c *Catalog) Lookup(resourceName, fileName string) (File, bool) {
	file, found := c.files[resourceName+"\x00"+fileName]
	return file, found
}

func (c *Catalog) ResourceByName(name string) (*Resource, bool) {
	resource, found := c.byName[name]
	return resource, found
}

func (c *Catalog) ResourceByNetID(id uint16) (*Resource, bool) {
	for index := range c.resources {
		if c.resources[index].NetID == id {
			return &c.resources[index], true
		}
	}
	return nil, false
}

type metaXML struct {
	XMLName          xml.Name          `xml:"meta"`
	Info             ResourceInfo      `xml:"info"`
	Settings         []ResourceSetting `xml:"settings>setting"`
	Scripts          []metaScript      `xml:"script"`
	Files            []metaFile        `xml:"file"`
	Configs          []metaConfig      `xml:"config"`
	Maps             []metaMap         `xml:"map"`
	Exports          []metaExport      `xml:"export"`
	Minimum          metaMinimum       `xml:"min_mta_version"`
	OOP              string            `xml:"oop"`
	DownloadPriority string            `xml:"download_priority_group"`
}

type metaScript struct {
	Source string `xml:"src,attr"`
	Type   string `xml:"type,attr"`
	Cache  string `xml:"cache,attr"`
}

type metaFile struct {
	Source   string `xml:"src,attr"`
	Download string `xml:"download,attr"`
}

type metaConfig struct {
	Source string `xml:"src,attr"`
	Type   string `xml:"type,attr"`
}

type metaMap struct {
	Source string `xml:"src,attr"`
}

type metaExport struct {
	Function string `xml:"function,attr"`
	Type     string `xml:"type,attr"`
}

type metaMinimum struct {
	Server string `xml:"server,attr"`
	Client string `xml:"client,attr"`
}

// Load walks root for meta.xml files. MTA grouping directories such as
// [gamemodes] are supported because the public resource name is the directory
// containing meta.xml, not the group path. Packages at <resource>/maps/<id>/
// are embedded in their owner as data instead of independently started code.
func Load(root string) (*Catalog, error) { return load(root, false) }

// LoadBootstrap excludes srload map packages and their files from startup.
func LoadBootstrap(root string) (*Catalog, error) { return load(root, true) }

func load(root string, bootstrapOnly bool) (*Catalog, error) {
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("absolute assets path: %w", err)
	}
	info, err := os.Stat(absoluteRoot)
	if err != nil {
		return nil, fmt.Errorf("assets directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("assets path %q is not a directory", absoluteRoot)
	}

	var manifests []string
	err = filepath.WalkDir(absoluteRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if bootstrapOnly && entry.IsDir() && entry.Name() == "maps" && filepath.Base(filepath.Dir(path)) == "srload" {
			return filepath.SkipDir
		}
		if entry.IsDir() && path != absoluteRoot && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.EqualFold(entry.Name(), "meta.xml") {
			manifests = append(manifests, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk assets: %w", err)
	}
	sort.Strings(manifests)
	// A resource may host map packages in maps/<id>/. Their client code is
	// downloaded as data and executed by its loader, never at bootstrap.
	manifestSet := make(map[string]bool)
	manifestByDir := make(map[string]string)
	for _, manifest := range manifests {
		manifestSet[manifest] = true
		manifestByDir[filepath.Dir(manifest)] = manifest
	}
	embedded := make(map[string][]string)
	for _, manifest := range manifests {
		mapsDir := filepath.Dir(filepath.Dir(manifest))
		owner := manifestByDir[filepath.Dir(mapsDir)]
		if filepath.Base(mapsDir) == "maps" && manifestSet[owner] {
			embedded[owner] = append(embedded[owner], manifest)
			manifestSet[manifest] = false
		}
	}

	catalog := &Catalog{root: absoluteRoot, byName: make(map[string]*Resource), files: make(map[string]File)}
	for _, manifest := range manifests {
		if !manifestSet[manifest] {
			continue
		}
		loaded, loadErr := loadManifestPolicy(manifest, bootstrapOnly)
		if loadErr != nil {
			return nil, loadErr
		}
		for _, child := range embedded[manifest] {
			if err := appendEmbeddedMap(&loaded, child); err != nil {
				return nil, err
			}
		}
		sort.Slice(loaded.Files, func(i, j int) bool { return loaded.Files[i].Name < loaded.Files[j].Name })
		if _, duplicate := catalog.byName[loaded.Name]; duplicate {
			return nil, fmt.Errorf("duplicate resource name %q", loaded.Name)
		}
		catalog.resources = append(catalog.resources, loaded)
		catalog.byName[loaded.Name] = &catalog.resources[len(catalog.resources)-1]
	}

	// Element and resource IDs are deterministic so protocol captures remain
	// stable across restarts. IDs 1..4095 are reserved for the root and players.
	for index := range catalog.resources {
		if 4096+index*2+1 > int(protocol.MaxElementID) || index+1 > int(^uint16(0)) {
			return nil, fmt.Errorf("too many resources for the MTA element/resource ID space")
		}
		resource := &catalog.resources[index]
		resource.NetID = uint16(index + 1)
		resource.StartCounter = 1
		resource.RootElementID = protocol.ElementID(4096 + index*2)
		resource.DynamicRootElementID = resource.RootElementID + 1
		catalog.byName[resource.Name] = resource
		for _, file := range resource.Files {
			catalog.files[resource.Name+"\x00"+file.Name] = file
		}
	}
	return catalog, nil
}

func loadManifest(manifestPath string) (Resource, error) {
	return loadManifestPolicy(manifestPath, false)
}

func loadManifestPolicy(manifestPath string, bootstrapOnly bool) (Resource, error) {
	directory := filepath.Dir(manifestPath)
	name := filepath.Base(directory)
	if err := validateResourceName(name); err != nil {
		return Resource{}, fmt.Errorf("%s: %w", manifestPath, err)
	}
	manifest, err := os.Open(manifestPath)
	if err != nil {
		return Resource{}, err
	}
	defer manifest.Close()
	var meta metaXML
	decoder := xml.NewDecoder(io.LimitReader(manifest, 2<<20))
	if err := decoder.Decode(&meta); err != nil {
		return Resource{}, fmt.Errorf("parse %s: %w", manifestPath, err)
	}

	result := Resource{
		Info:             meta.Info,
		Settings:         meta.Settings,
		Name:             name,
		Directory:        directory,
		ManifestPath:     manifestPath,
		MinServerVersion: meta.Minimum.Server,
		MinClientVersion: meta.Minimum.Client,
		OOP:              parseBool(meta.OOP, false),
	}
	if strings.TrimSpace(meta.DownloadPriority) != "" {
		priority, parseErr := strconv.ParseInt(strings.TrimSpace(meta.DownloadPriority), 10, 32)
		if parseErr != nil {
			return Resource{}, fmt.Errorf("%s: invalid download_priority_group: %w", manifestPath, parseErr)
		}
		result.DownloadPriorityGroup = int32(priority)
	}

	seen := make(map[string]struct{})
	add := func(source string, fileType byte, autoDownload bool) error {
		wireName, filePath, cleanErr := resolveDeclaredFile(directory, source)
		if cleanErr != nil {
			return fmt.Errorf("%s: %w", manifestPath, cleanErr)
		}
		if _, duplicate := seen[wireName]; duplicate {
			return fmt.Errorf("%s: file %q is declared more than once", manifestPath, wireName)
		}
		seen[wireName] = struct{}{}
		file, hashErr := fingerprint(wireName, filePath, fileType, autoDownload)
		if hashErr != nil {
			return fmt.Errorf("%s: %w", manifestPath, hashErr)
		}
		result.Files = append(result.Files, file)
		return nil
	}

	for _, script := range meta.Scripts {
		scriptType := strings.ToLower(strings.TrimSpace(script.Type))
		switch scriptType {
		case "client", "shared":
			if script.Cache != "" && !parseBool(script.Cache, true) {
				return Resource{}, fmt.Errorf("%s: client script %q uses cache=false; no-cache script transport is not implemented", manifestPath, script.Source)
			}
			if err := add(script.Source, protocol.ResourceFileClientScript, true); err != nil {
				return Resource{}, err
			}
			result.ClientScripts = append(result.ClientScripts, result.Files[len(result.Files)-1].Name)
		case "", "server":
			result.Warnings = append(result.Warnings, fmt.Sprintf("server Lua script %q is ignored; implement its logic in internal/", script.Source))
		default:
			return Resource{}, fmt.Errorf("%s: script %q has unknown type %q", manifestPath, script.Source, script.Type)
		}
	}
	for _, file := range meta.Files {
		if err := add(file.Source, protocol.ResourceFileClientFile, parseBool(file.Download, true)); err != nil {
			return Resource{}, err
		}
	}
	for _, config := range meta.Configs {
		if strings.EqualFold(strings.TrimSpace(config.Type), "client") {
			if err := add(config.Source, protocol.ResourceFileClientConfig, true); err != nil {
				return Resource{}, err
			}
		} else {
			result.Warnings = append(result.Warnings, fmt.Sprintf("server config %q is not exposed to clients", config.Source))
		}
	}
	for _, item := range meta.Maps {
		wireName, filePath, cleanErr := resolveDeclaredFile(directory, item.Source)
		if cleanErr != nil {
			return Resource{}, fmt.Errorf("%s: %w", manifestPath, cleanErr)
		}
		result.Maps = append(result.Maps, MapFile{Name: wireName, Path: filePath})
	}
	for _, export := range meta.Exports {
		exportType := strings.ToLower(strings.TrimSpace(export.Type))
		if export.Function != "" && (exportType == "client" || exportType == "shared") {
			result.ClientExports = append(result.ClientExports, export.Function)
		}
	}
	sort.Slice(result.Files, func(i, j int) bool { return result.Files[i].Name < result.Files[j].Name })
	return result, nil
}

func validateResourceName(name string) error {
	if name == "" || len(name) > 255 || name == "." || name == ".." {
		return fmt.Errorf("invalid resource name %q", name)
	}
	if strings.ContainsAny(name, `/\\:*?"<>|`) {
		return fmt.Errorf("resource name %q contains unsupported characters", name)
	}
	return nil
}

func resolveDeclaredFile(directory, source string) (string, string, error) {
	source = strings.ReplaceAll(strings.TrimSpace(source), "\\", "/")
	if source == "" || strings.HasPrefix(source, "/") || strings.ContainsAny(source, ":*?") {
		return "", "", fmt.Errorf("unsupported or empty declared file path %q", source)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(source)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", "", fmt.Errorf("declared file escapes its resource: %q", source)
	}
	candidate := filepath.Join(directory, filepath.FromSlash(clean))
	resolvedDirectory, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", "", err
	}
	resolvedFile, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", "", fmt.Errorf("declared file %q: %w", source, err)
	}
	relative, err := filepath.Rel(resolvedDirectory, resolvedFile)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("declared file escapes its resource through a symlink: %q", source)
	}
	return clean, resolvedFile, nil
}

func fingerprint(name, path string, fileType byte, autoDownload bool) (File, error) {
	handle, err := os.Open(path)
	if err != nil {
		return File{}, err
	}
	defer handle.Close()
	md5Hash := md5.New()
	crcHash := crc32.NewIEEE()
	size, err := io.Copy(io.MultiWriter(md5Hash, crcHash), handle)
	if err != nil {
		return File{}, err
	}
	var digest [16]byte
	copy(digest[:], md5Hash.Sum(nil))
	return File{Name: name, Path: path, Type: fileType, CRC32: crcHash.Sum32(), MD5: digest, Size: uint64(size), AutoDownload: autoDownload}, nil
}

func parseBool(value string, fallback bool) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
