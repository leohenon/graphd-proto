package indexer

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

func Walk(root string) ([]string, error) {
	ignorePatterns := loadGitignore(root)

	defaultIgnore := []string{
		".git", ".graphd", "node_modules", "__pycache__",
		".next", "dist", "build", "target", "vendor",
		".venv", "venv", ".mypy_cache", ".pytest_cache",
	}

	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		if rel == "." {
			return nil
		}

		name := info.Name()

		if info.IsDir() {
			for _, d := range defaultIgnore {
				if name == d {
					return filepath.SkipDir
				}
			}
			if matchesAny(rel+"/", ignorePatterns) {
				return filepath.SkipDir
			}
			return nil
		}

		if LanguageForFile(path) == "" {
			return nil
		}

		if matchesAny(rel, ignorePatterns) {
			return nil
		}

		files = append(files, path)
		return nil
	})
	return files, err
}

func loadGitignore(root string) []string {
	f, err := os.Open(filepath.Join(root, ".gitignore"))
	if err != nil {
		return nil
	}
	defer f.Close()

	var patterns []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}

func matchesAny(path string, patterns []string) bool {
	for _, p := range patterns {
		p = strings.TrimSuffix(p, "/")
		if matched, _ := filepath.Match(p, filepath.Base(path)); matched {
			return true
		}
		if matched, _ := filepath.Match(p, path); matched {
			return true
		}
	}
	return false
}
