package dump

import (
	"bytes"
	"testing"
)

func TestYAMLPreservesMappingOrder(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	const body = "name: example\nconfig:\n  port: 8080\n  host: localhost\n"
	var out bytes.Buffer
	if err := YAML(&out, []byte(body)); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != body {
		t.Fatalf("got:\n%swant:\n%s", got, body)
	}
}

func TestFormattedYAMLFieldOrder(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	data := struct{ Name, Address string }{"example", "localhost"}
	for _, format := range []string{YAMLFormat, YMLFormat} {
		var out bytes.Buffer
		if err := Formatted(&out, format, data); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != "name: example\naddress: localhost\n" {
			t.Errorf("%s output: %q", format, got)
		}
	}
}

func TestYAMLSequenceFallback(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	const body = "- name: example\n  address: localhost"
	var out bytes.Buffer
	if err := YAML(&out, []byte(body)); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != body+"\n" {
		t.Fatalf("unexpected sequence: %q", got)
	}
}
