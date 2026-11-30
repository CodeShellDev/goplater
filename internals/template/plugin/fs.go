package goplaterfuncs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/codeshelldev/goplater/internals/template/context"
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
	"github.com/codeshelldev/goplater/utils/fsutils"
)

const MAX_READ_DEPTH = 32

// Reads and templates file.
//
// @param path string
// @returns string
// @returns error
//
// @example
//	 +{{ read "/path/to/file" }}
var readFunc = plugins.NewFunc("read", read)

func read(rt *gplt.Runtime, ctx *gplt.Context, path string) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}

	content, ctx, err := readHandler(tmplContext, path)

	if err != nil {
		return "", err
	}

	content, err = rt.GetEngine().Execute("read::" + path, content, nil, rt.GetEngineOptions(), ctx)

	if err != nil {
		return "", fmt.Errorf("could not template %q: %w", path, err)
	}

	return content, nil
}

// Reads file (without templating).
//
// @param path string
// @returns string
// @returns error
//
// @example
//	 +{{ readRaw "/path/to/file" }}
var readRawFunc = plugins.NewFunc("readRaw", readRaw)

func readRaw(_ *gplt.Runtime, ctx *gplt.Context, path string) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}
	
	filePathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return "", fmt.Errorf("could not resolve %q: %w", path, err)
	}

	res, err := SafeRead(filePathAbs, tmplContext)

	if err != nil {
		return "", err
	}

	return res, nil
}

// Reads file and passes arguments to it.
// Arguments are available as `.arg` in the file being read.
//
// @param path string
// @param args any
// @returns string
// @returns error
//
// @example
//	 +{{ readArgs "/path/to/file" (list "my" "args") }}
var readArgsFunc = plugins.NewFunc("readArgs", readArgs)

func readArgs(rt *gplt.Runtime, ctx *gplt.Context, path string, args any) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}
	
	content, newContext, err := readHandler(tmplContext, path)

	if err != nil {
		return "", err
	}

	data := map[string]any{
		"args": args,
	}

	content, err = rt.GetEngine().Execute("read::" + path, content, data, rt.GetEngineOptions(), newContext)

	if err != nil {
		return "", fmt.Errorf("could not template %q: %w", path, err)
	}

	return content, nil
}

func readHandler(tmplContext *context.TemplateContext, path string) (string, *gplt.Context, error) {
	if tmplContext.Local.Depth >= MAX_READ_DEPTH {
		return "", nil, fmt.Errorf("read %q exceeds max depth %d (cycle?)", path, MAX_READ_DEPTH)
	}

	filePathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return "", nil, fmt.Errorf("could not resolve %q: %w", path, err)
	}

	chain := append(slices.Clone(tmplContext.Local.Chain), tmplContext.Local.Invoker)

	if slices.Contains(chain, filePathAbs) {
		return "", nil, fmt.Errorf("read %q is a cycle: already in read chain", path)
	}

	res, err := SafeRead(filePathAbs, tmplContext)
	if err != nil {
		return "", nil, fmt.Errorf("could not read %q: %w", path, err)
	}

	// copy local
	c := *tmplContext
	c.Local.Chain = chain
	c.Local.Invoker = filePathAbs
	c.Local.Depth++

	newContext := &gplt.Context{}
	newContext.Set(context.TemplateContextKey, &c)

	return res, newContext, nil
}

// Writes to a file path.
//
// @param path string
// @param content string
// @returns error
//
// @example
//	 +{{ write "/path/to/file" "Hello" }}
var writeFunc = plugins.NewFunc("write", write)

func write(_ *gplt.Runtime, ctx *gplt.Context, path string, content string) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}

	filePathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return "", fmt.Errorf("could not resolve %q: %w", path, err)
	}

	return "", fsutils.WithAllowedRoot(filePathAbs, tmplContext.Options.AllowedOutputs,
		func(root *os.Root, relative string) error {
			if tmplContext.Options.DryRun {
				return nil
			}

			return root.WriteFile(relative, []byte(content), 0644)
		},
	)
}

// Removes a file or folder at a given path.
//
// @param path string
// @returns error
//
// @example
//	 +{{ fsRemove "/path/to/file/or/folder" }}
var fsRemoveFunc = plugins.NewFunc("fsRemove", fsRemove)

func fsRemove(_ *gplt.Runtime, ctx *gplt.Context, path string) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}
	
	absPath, err := ResolvePath(tmplContext, path)
	if err != nil {
		return "", fmt.Errorf("could not resolve %q: %w", path, err)
	}

	return "", fsutils.WithAllowedRoot(absPath, tmplContext.Options.AllowedOutputs,
		func(root *os.Root, relative string) error {
			if tmplContext.Options.DryRun {
				return nil
			}

			return root.RemoveAll(relative)
		},
	)
}

// Creates directory at path.
//
// @param path string
// @returns error
//
// @example
//	 +{{ mkdir "/path/to/somewhere/" }}
var mkdirFunc = plugins.NewFunc("mkdir", mkdir)

func mkdir(_ *gplt.Runtime, ctx *gplt.Context, path string) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}

	folderPathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return "", fmt.Errorf("could not resolve %q: %w", path, err)
	}

	return "", fsutils.WithAllowedRoot(folderPathAbs, tmplContext.Options.AllowedOutputs,
		func(root *os.Root, relative string) error {
			if tmplContext.Options.DryRun {
				return nil
			}

			return root.MkdirAll(relative, 0755)
		},
	)
}

// Appends to an existing file.
//
// @param path string
// @param content string
// @returns error
//
// @example
//	 +{{ appendFile "/path/to/somewhere/" "Goodbye" }}
var appendFileFunc = plugins.NewFunc("appendFile", appendFile)

func appendFile(_ *gplt.Runtime, ctx *gplt.Context, path string, content string) (string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return "", err
	}

	filePathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return "", fmt.Errorf("could not resolve %q: %w", path, err)
	}

	return "", fsutils.WithAllowedRoot(filePathAbs, tmplContext.Options.AllowedOutputs,
		func(root *os.Root, relative string) error {
			if tmplContext.Options.DryRun {
				return nil
			}

			f, err := root.OpenFile(relative, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
			if err != nil {
				return err
			}
			defer f.Close()

			_, err = f.WriteString(content)
			return err
		},
	)
}

// Returns if a file or folder exists at a given path.
//
// @param path string
// @returns bool
// @returns error
//
// @example
//	 +{{ if (fsExists "/path/to/somewhere") }}
//		Path exists!
//	 +{{ end }}
var fsExistsFunc = plugins.NewFunc("fsExists", fsExists)

func fsExists(_ *gplt.Runtime, ctx *gplt.Context, path string) (bool, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return false, err
	}

	absPath, err := ResolvePath(tmplContext, path)
	if err != nil {
		return false, fmt.Errorf("could not resolve %q: %w", path, err)
	}

	err = fsutils.WithAllowedRoot(absPath, tmplContext.Options.AllowedInputs, func(root *os.Root, relative string) error {
		_, err := root.Stat(relative)
		return err
	})

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return err == nil, nil
}

// Returns if a file exists at a given path.
//
// @param path string
// @returns bool
// @returns error
//
// @example
//	 +{{ if (isFile "/path/to/file") }}
//		Path is a file!
//	 +{{ end }}
var isFileFunc = plugins.NewFunc("isFile", isFile)

func isFile(_ *gplt.Runtime, ctx *gplt.Context, path string) (bool, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return false, err
	}

	absPath, err := ResolvePath(tmplContext, path)
	if err != nil {
		return false, fmt.Errorf("could not resolve %q: %w", path, err)
	}

	var info os.FileInfo

	err = fsutils.WithAllowedRoot(absPath, tmplContext.Options.AllowedInputs, func(root *os.Root, relative string) error {
		i, err := root.Stat(relative)
		info = i
		return err
	})

	if err != nil {
		return false, nil
	}

	return info.Mode().IsRegular(), nil
}

// Returns if a folder exists at a given path.
//
// @param path string
// @returns bool
// @returns error
//
// @example
//	 +{{ if (isDir "/path/to/somewhere") }}
//		Path is a folder!
//	 +{{ end }}
var isDirFunc = plugins.NewFunc("isDir", isDir)

func isDir(_ *gplt.Runtime, ctx *gplt.Context, path string) (bool, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return false, err
	}

	absPath, err := ResolvePath(tmplContext, path)
	if err != nil {
		return false, fmt.Errorf("could not resolve %q: %w", path, err)
	}

	var info os.FileInfo

	err = fsutils.WithAllowedRoot(absPath, tmplContext.Options.AllowedInputs, func(root *os.Root, relative string) error {
		i, err := root.Stat(relative)
		info = i
		return err
	})

	if err != nil {
		return false, nil
	}

	return info.IsDir(), nil
}

// Returns all files and folders inside of a given directory.
//
// @param path string
// @returns []string
// @returns error
//
// @example
//	 +{{ join ", " (listDir "/path/to") }}
// @output
//	 /path/to/file1.txt, /path/to/file2.txt, /path/to/folder
var listDirFunc = plugins.NewFunc("listDir", listDir)

func listDir(_ *gplt.Runtime, ctx *gplt.Context, path string) ([]string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return nil, err
	}

	folderPathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return nil, fmt.Errorf("could not resolve %q: %w", path, err)
	}

	var entries []os.DirEntry

	err = fsutils.WithAllowedRoot(folderPathAbs, tmplContext.Options.AllowedInputs, func(root *os.Root, relative string) error {
		e, err := fs.ReadDir(root.FS(), filepath.ToSlash(relative))
		entries = e
		return err
	})

	if err != nil  {
		return nil, err
	}

	result := make([]string, 0, len(entries))

	for _, entry := range entries {
		result = append(result, entry.Name())
	}

	return result, nil
}

// Returns all files and folders recursively under a given directory.
//
// @param path string
// @returns []string
// @returns error
//
// @example
//	 +{{ join ", " (walkDir "/path/to") }}
// @output
//	 /path/to/file1.txt, /path/to/file2.txt, /path/to/folder, /path/to/folder/file3.txt
var walkDirFunc = plugins.NewFunc("walkDir", walkDir)

func walkDir(_ *gplt.Runtime, ctx *gplt.Context, path string) ([]string, error) {
	tmplContext, err := context.Extract(ctx)

	if err != nil {
		return nil, err
	}

	folderPathAbs, err := ResolvePath(tmplContext, path)
	if err != nil {
		return nil, fmt.Errorf("could not resolve %q: %w", path, err)
	}
	
	paths := []string{}

	err = fsutils.WithAllowedRoot(folderPathAbs, tmplContext.Options.AllowedInputs, func(root *os.Root, relative string) error {
		return fs.WalkDir(root.FS(), filepath.ToSlash(relative), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			paths = append(paths, filepath.Join(root.Name(), filepath.FromSlash(path)))

			return nil
		})
	})

	return paths, err
}

// Joins paths together.
//
// @param paths []string
// @returns string
var joinPathFunc = plugins.NewFunc("joinPath", joinPath)

func joinPath(_ *gplt.Runtime, _ *gplt.Context, paths ...string) string {
	return filepath.Join(paths...)
}

// Returns the last element of a path.
//
// @param path string
// @returns string
var basePathFunc = plugins.NewFunc("basePath", basePath)

func basePath(_ *gplt.Runtime, _ *gplt.Context, path string) string {
	return filepath.Base(path)
}

// Returns all but the last element of a path.
//
// @param path string
// @returns string
var pathDirFunc = plugins.NewFunc("pathDir", pathDir)

func pathDir(_ *gplt.Runtime, _ *gplt.Context, path string) string {
	return filepath.Dir(path)
}

// Returns the file name extension of a file path.
//
// @param path string
// @returns string
var fileExtFunc = plugins.NewFunc("fileExt", fileExt)

func fileExt(_ *gplt.Runtime, _ *gplt.Context, path string) string {
	return filepath.Ext(path)
}

// Returns an absolute representation of a given path. 
// If the path is not absolute it will be joined with the current working directory to turn it into an absolute path.
//
// @param path string
// @returns string
// @returns error
var absPathFunc = plugins.NewFunc("absPath", absPath)

func absPath(_ *gplt.Runtime, _ *gplt.Context, path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	return absPath, nil
}

// Returns a relative path that is lexically equivalent to targetPath when joined to basePath with an intervening separator.
// The returned path will always be relative to basePath, even if basePath and targetPath share no elements.
//
// @param basePath string
// @param targetPath string
// @returns string
// @returns error
var relPathFunc = plugins.NewFunc("relPath", relPath)

func relPath(_ *gplt.Runtime, _ *gplt.Context, basePath string, targetPath string) (string, error) {
	relPath, err := filepath.Rel(basePath, targetPath)
	if err != nil {
		return "", err
	}

	return relPath, nil
}