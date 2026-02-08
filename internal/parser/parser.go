package parser

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

var (
	reProvide = regexp.MustCompile(`goog\.provide\(['"](.+?)['"]\)`)
	reRequire = regexp.MustCompile(`goog\.require\(['"](.+?)['"]\)`)
	reAssign  = regexp.MustCompile(`^([\w.]+(?:\.prototype\.\w+)?)\s*=\s*function\s*\(`)
)

type Symbol struct {
	FQN      string
	FilePath string
	Line     int
	Col      int
	EndLine  int
	EndCol   int
}

func ParseFile(path string) ([]Symbol, error) {
	// TODO - Implement this
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	// TODO AI: Please verify that this actually closes when the function returns
	defer file.Close()

	symbols := []Symbol{}
	scanner := bufio.NewScanner(file)
	lineNum := 0
	isClosureFile := false
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		// TODO - Implement actual parsing logic here
		// symbols = append(symbols, Symbol{
		// 	Name: "TODO",
		// 	FQN:  line,
		// 	File: path,
		// })

		matchesProvide := reProvide.FindStringSubmatch(line)
		matchesRequire := reRequire.FindStringSubmatch(line)
		matchesAssign := reAssign.FindStringSubmatch(line)

		// If the file contains either a goog.provide or a goog.require statement,
		// we consider it a Closure file.
		if matchesProvide != nil || matchesRequire != nil {
			isClosureFile = true
		}

		if matchesProvide != nil {
			fqn := matchesProvide[1]
			col := strings.Index(line, fqn)
			symbols = append(symbols, Symbol{
				FQN:      fqn,
				FilePath: path,
				Line:     lineNum,
				Col:      col,
				EndLine:  lineNum,
				EndCol:   col + len(fqn),
			})
		} else if matchesAssign != nil {
			fqn := matchesAssign[1]
			col := strings.Index(line, fqn)
			symbols = append(symbols, Symbol{
				FQN:      fqn,
				FilePath: path,
				Line:     lineNum,
				Col:      col,
				EndLine:  lineNum,
				EndCol:   col + len(fqn),
			})
		}
	}

	if !isClosureFile {
		// If the file doesn't contain any Closure-specific statements, we can skip it.
		return nil, nil
	}

	return symbols, nil
}
