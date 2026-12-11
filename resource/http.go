package resource

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func (c *Catalog) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/mta_client_firewall_probe/" || request.URL.Path == "/mta_client_firewall_probe" {
			response.WriteHeader(http.StatusOK)
			return
		}
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			response.Header().Set("Allow", "GET, HEAD")
			http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		path := strings.TrimPrefix(request.URL.Path, "/")
		separator := strings.IndexByte(path, '/')
		if separator <= 0 || separator == len(path)-1 {
			http.NotFound(response, request)
			return
		}
		resourceName, fileName := path[:separator], path[separator+1:]
		if strings.Contains(fileName, "\\") || fileName == ".." || strings.HasPrefix(fileName, "../") || strings.Contains(fileName, "/../") {
			http.NotFound(response, request)
			return
		}
		file, found := c.Lookup(resourceName, fileName)
		if !found {
			http.NotFound(response, request)
			return
		}
		handle, err := os.Open(file.Path)
		if err != nil {
			http.Error(response, "resource unavailable", http.StatusInternalServerError)
			return
		}
		defer handle.Close()
		info, err := handle.Stat()
		if err != nil {
			http.Error(response, "resource unavailable", http.StatusInternalServerError)
			return
		}
		etag := fmt.Sprintf("\"%x\"", file.MD5)
		response.Header().Set("ETag", etag)
		response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		response.Header().Set("Content-Type", "application/octet-stream")
		response.Header().Set("Content-Length", strconv.FormatUint(file.Size, 10))
		if request.Header.Get("If-None-Match") == etag {
			response.WriteHeader(http.StatusNotModified)
			return
		}
		http.ServeContent(response, request, file.Name, info.ModTime(), handle)
	})
}
