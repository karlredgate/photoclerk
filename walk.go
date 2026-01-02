package main

import (
    "fmt"
    "os"
    "strings"
    "path/filepath"
)

type FileInfo struct {
    Filename string
    ImageType string
}

type DirectoryInfo struct {
    Pathname string
    Files   []*FileInfo
}

var Directories []*DirectoryInfo

func init() {
    Directories = make([]*DirectoryInfo,0)
}

func walk(dir string) {
    entries, err := os.ReadDir(dir)
    if err != nil {
	fmt.Println("Failed to read dir", dir)
	return
    }

    dinfo := &DirectoryInfo{
	Pathname: dir,
	Files: make([]*FileInfo,0),
    }

    for _, entry := range entries {
	filename := entry.Name()

	if entry.IsDir() {
	    walk( filepath.Join(dir, filename) )
	    continue
	}

        ext := strings.ToUpper(filepath.Ext(filename))
	if isImage(ext) {
	    info := &FileInfo{
		Filename:filename,
		ImageType: ext,
	    }
	    dinfo.Files = append(dinfo.Files, info)
	}
    }

    if len(dinfo.Files) == 0 {
	return // Dir has no images - skip
    }

    Directories = append(Directories, dinfo)
    fmt.Println("Added dir:", dinfo.Pathname)
}

func isImage(ext string) bool {
    switch ext {
    case ".PNG": return true
    case ".JPG": return true
    case ".JPEG": return true
    case ".GIF": return true
    case ".WEBP": return true
    }
    return false
}
