package kb

import (
	"bufio"
	"io"
	"strings"
)

func ExtractText(reader io.Reader) (string, error) {
	var sb strings.Builder
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		sb.WriteString(scanner.Text())
		sb.WriteString("\n")
	}
	return sb.String(), scanner.Err()
}
