package ctl

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCreateDiagramFromDacFileReordersChildrenInLinkOrder(t *testing.T) {
	const input = `Diagram:
  Resources:
    Canvas:
      Type: AWS::Diagram::Canvas
      Direction: horizontal
      Options:
        UnorderedChildren: true
      Children: [A, B, C]
    A:
      Type: AWS::Diagram::Resource
      Title: Alpha
    B:
      Type: AWS::Diagram::Resource
      Title: Beta
    C:
      Type: AWS::Diagram::Resource
      Title: Gamma
  Links:
    - Source: A
      Target: B
      Type: orthogonal
    - Source: A
      Target: C
      Type: orthogonal
`

	dir := t.TempDir()
	render := func(name, template string) []byte {
		t.Helper()
		source := filepath.Join(dir, name+".yaml")
		if err := os.WriteFile(source, []byte(template), 0600); err != nil {
			t.Fatal(err)
		}
		output := filepath.Join(dir, name+".png")
		if err := CreateDiagramFromDacFile(source, &output, &CreateOptions{OverrideFont: "goregular"}); err != nil {
			t.Fatal(err)
		}
		png, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return png
	}

	// A → B is already adjacent. A → C then moves C between A and B.
	explicitOrder := strings.NewReplacer(
		"UnorderedChildren: true", "UnorderedChildren: false",
		"Children: [A, B, C]", "Children: [A, C, B]",
	).Replace(input)
	want := render("explicit-order", explicitOrder)
	for attempt := range 24 {
		if got := render("unordered-"+strconv.Itoa(attempt), input); !bytes.Equal(got, want) {
			t.Fatalf("render %d differs from the explicit A, C, B layout", attempt+1)
		}
	}
}
