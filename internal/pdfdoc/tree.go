package pdfdoc

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// NodeType distinguishes folder nodes from PDF file nodes in the scanned tree.
type NodeType string

const (
	NodeFolder NodeType = "folder"
	NodeFile   NodeType = "file"
)

// TreeNode represents either a directory containing PDFs or a single PDF file.
type TreeNode struct {
	Type     NodeType
	Name     string
	Path     string
	RelPath  string
	Expanded bool
	Children []*TreeNode
}

// FileEntry is a flattened PDF file entry matching visible tree traversal order.
type FileEntry struct {
	Name    string
	Path    string
	RelPath string
}

// ScanResult holds both the hierarchical tree and the flat ordered list of PDFs.
type ScanResult struct {
	RootDir string
	Tree    []*TreeNode
	Files   []FileEntry
}

// ScanFolder recursively scans root for .pdf files and returns a sorted tree
// omitting hidden entries and directories that contain no PDF files.
func ScanFolder(root string) (*ScanResult, error) {
	cleanRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: resolve folder %q: %w", root, err)
	}
	info, err := os.Stat(cleanRoot)
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: stat folder %q: %w", cleanRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("pdfdoc: %q is not a directory", cleanRoot)
	}

	children, err := scanDir(cleanRoot, cleanRoot)
	if err != nil {
		return nil, err
	}

	return &ScanResult{
		RootDir: cleanRoot,
		Tree:    children,
		Files:   FlattenFiles(children),
	}, nil
}

func scanDir(root, dir string) ([]*TreeNode, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: read dir %q: %w", dir, err)
	}

	var folders []*TreeNode
	var files []*TreeNode

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		fullPath := filepath.Join(dir, name)
		rel, err := filepath.Rel(root, fullPath)
		if err != nil {
			rel = name
		}
		rel = filepath.ToSlash(rel)

		if entry.IsDir() {
			sub, err := scanDir(root, fullPath)
			if err != nil {
				// Skip unreadable subdirectories rather than aborting the whole scan.
				if os.IsPermission(err) {
					continue
				}
				return nil, err
			}
			if len(sub) == 0 {
				continue
			}
			folders = append(folders, &TreeNode{
				Type:     NodeFolder,
				Name:     name,
				Path:     fullPath,
				RelPath:  rel,
				Expanded: true,
				Children: sub,
			})
			continue
		}

		if strings.EqualFold(filepath.Ext(name), ".pdf") {
			files = append(files, &TreeNode{
				Type:    NodeFile,
				Name:    name,
				Path:    fullPath,
				RelPath: rel,
			})
		}
	}

	sortNodes(folders)
	sortNodes(files)
	return append(folders, files...), nil
}

// ScanFS scans an fs.FS (such as an NSGo core.Directory on sandboxed targets) for PDFs.
func ScanFS(fsys fs.FS, rootDir string) (*ScanResult, error) {
	children, err := scanFSDir(fsys, ".", rootDir)
	if err != nil {
		return nil, err
	}
	return &ScanResult{
		RootDir: rootDir,
		Tree:    children,
		Files:   FlattenFiles(children),
	}, nil
}

func scanFSDir(fsys fs.FS, dir, rootDir string) ([]*TreeNode, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var folders []*TreeNode
	var files []*TreeNode
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		rel := name
		if dir != "." {
			rel = dir + "/" + name
		}
		fullPath := rel
		if rootDir != "" {
			fullPath = filepath.Join(rootDir, filepath.FromSlash(rel))
		}
		if entry.IsDir() {
			sub, err := scanFSDir(fsys, rel, rootDir)
			if err != nil {
				continue
			}
			if len(sub) == 0 {
				continue
			}
			folders = append(folders, &TreeNode{
				Type:     NodeFolder,
				Name:     name,
				Path:     fullPath,
				RelPath:  rel,
				Expanded: true,
				Children: sub,
			})
			continue
		}
		if strings.EqualFold(filepath.Ext(name), ".pdf") {
			files = append(files, &TreeNode{
				Type:    NodeFile,
				Name:    name,
				Path:    fullPath,
				RelPath: rel,
			})
		}
	}
	sortNodes(folders)
	sortNodes(files)
	return append(folders, files...), nil
}

// FromFiles builds a flat ScanResult from individually picked PDF paths.
func FromFiles(paths []string) *ScanResult {
	var nodes []*TreeNode
	seen := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		if p == "" || !strings.EqualFold(filepath.Ext(p), ".pdf") {
			continue
		}
		clean := filepath.Clean(p)
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		name := filepath.Base(clean)
		nodes = append(nodes, &TreeNode{
			Type:    NodeFile,
			Name:    name,
			Path:    clean,
			RelPath: name,
		})
	}
	sortNodes(nodes)
	return &ScanResult{
		Tree:  nodes,
		Files: FlattenFiles(nodes),
	}
}

// FilterTree returns a filtered clone of nodes matching query (case-insensitive substring on name/relpath).
func FilterTree(nodes []*TreeNode, query string) []*TreeNode {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nodes
	}
	var out []*TreeNode
	for _, n := range nodes {
		if n.Type == NodeFolder {
			sub := FilterTree(n.Children, q)
			if len(sub) > 0 {
				cp := *n
				cp.Expanded = true
				cp.Children = sub
				out = append(out, &cp)
			}
			continue
		}
		if strings.Contains(strings.ToLower(n.Name), q) || strings.Contains(strings.ToLower(n.RelPath), q) {
			cp := *n
			out = append(out, &cp)
		}
	}
	return out
}

// FlattenFiles extracts all PDF file nodes in deterministic depth-first display order.
func FlattenFiles(nodes []*TreeNode) []FileEntry {
	var out []FileEntry
	var walk func([]*TreeNode)
	walk = func(list []*TreeNode) {
		for _, n := range list {
			if n.Type == NodeFile {
				out = append(out, FileEntry{Name: n.Name, Path: n.Path, RelPath: n.RelPath})
			} else {
				walk(n.Children)
			}
		}
	}
	walk(nodes)
	return out
}

func sortNodes(nodes []*TreeNode) {
	sort.Slice(nodes, func(i, j int) bool {
		a := strings.ToLower(nodes[i].Name)
		b := strings.ToLower(nodes[j].Name)
		if a != b {
			return a < b
		}
		return nodes[i].Name < nodes[j].Name
	})
}
