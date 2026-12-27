package npmgraph

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func globReadDirWith(dir string, read func(string) ([]os.DirEntry, error)) ([]string, error) {
	entries, err := read(dir)
	if err != nil {
		if ignorableGlobRead(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names, nil
}

func globReadDir(dir string) ([]string, error) {
	return globReadDirWith(dir, os.ReadDir)
}

func globProcessLiteralWith(dir, name string, lstat func(string) (os.FileInfo, error)) ([]string, error) {
	_, err := lstat(filepath.Join(dir, name))
	if err != nil && (errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)) {
		return []string{}, nil
	}
	return []string{name}, nil
}

func globProcessLiteral(dir, name string) ([]string, error) {
	return globProcessLiteralWith(dir, name, os.Lstat)
}

func globProcessSegment(dir string, segment segmentPattern) ([]string, error) {
	names, err := globReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := []string{}
	dotOK := segment.dot || strings.HasPrefix(segment.raw, ".")
	for _, name := range names {
		if strings.HasPrefix(name, ".") && !dotOK {
			continue
		}
		if segment.matches(name) {
			out = append(out, name)
		}
	}
	return out, nil
}

func globProcessGlobstar(dir string, rest []segmentPattern) ([]string, error) {
	star := segmentPattern{globstar: true, raw: "**"}
	return globWalk(dir, append([]segmentPattern{star}, rest...))
}

func globWalk(dir string, pattern []segmentPattern) ([]string, error) {
	return globWalkWithMark(dir, pattern, false)
}

func globWalkWithMark(dir string, pattern []segmentPattern, mark bool) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	type state struct {
		rel        string
		index      int
		inGlobstar bool
	}
	visited := map[state]bool{}
	emit := func(name string) {
		name = filepath.ToSlash(name)
		if mark {
			path := filepath.Join(dir, filepath.FromSlash(name))
			info, err := os.Lstat(path)
			if err != nil && (errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)) {
				return
			}
			if err == nil && info.Mode()&os.ModeSymlink != 0 {
				if target, statErr := os.Stat(path); statErr == nil {
					info = target
				}
			}
			if info != nil && info.IsDir() && !strings.HasSuffix(name, "/") {
				name += "/"
			}
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	var visit func(string, int, bool) error
	visit = func(rel string, index int, inGlobstar bool) error {
		key := state{rel, index, inGlobstar}
		if visited[key] {
			return nil
		}
		visited[key] = true
		for index < len(pattern) && !pattern[index].globstar && pattern[index].regexp == nil {
			rel = filepath.Join(rel, pattern[index].literal)
			index++
		}
		if index == len(pattern) {
			name := rel
			if name == "." {
				name = ""
			}
			matches, err := globProcessLiteral(dir, name)
			if err != nil {
				return err
			}
			for _, match := range matches {
				emit(match)
			}
			return nil
		}
		current := filepath.Join(dir, rel)
		isLink := false
		if inGlobstar {
			info, err := os.Lstat(current)
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
			} else {
				isLink = info.Mode()&os.ModeSymlink != 0
				if !isLink && !info.IsDir() {
					return nil
				}
			}
		}
		names, err := globReadDir(current)
		if err != nil {
			if rel != "" && rel != "." && (errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.ENOTSUP)) {
				return nil
			}
			return err
		}
		if names == nil {
			return nil
		}
		if pattern[index].globstar {
			if err := visit(rel, index+1, false); err != nil {
				return err
			}
			if isLink && inGlobstar {
				return nil
			}
			for _, name := range names {
				if strings.HasPrefix(name, ".") && !pattern[index].dot {
					continue
				}
				child := filepath.Join(rel, name)
				if err := visit(child, index+1, true); err != nil {
					return err
				}
				if err := visit(child, index, true); err != nil {
					return err
				}
			}
			return nil
		}
		dotOK := pattern[index].dot || strings.HasPrefix(pattern[index].raw, ".")
		for _, name := range names {
			if strings.HasPrefix(name, ".") && !dotOK {
				continue
			}
			if pattern[index].matches(name) {
				if index == len(pattern)-1 {
					emit(filepath.Join(rel, name))
					continue
				}
				if err := visit(filepath.Join(rel, name), index+1, false); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit("", 0, false); err != nil {
		return nil, err
	}
	sortGlobMatches(out)
	return out, nil
}
