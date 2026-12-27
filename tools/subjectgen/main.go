// Command subjectgen turns subjects.yaml into subject builders and kind
// tables for Go, C# and Swift.
package main

import (
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Spec mirrors subjects.yaml.
type Spec struct {
	Version  int              `yaml:"version"`
	Tokens   map[string]Token `yaml:"tokens"`
	Subjects []Subject        `yaml:"subjects"`
	Storage  []Storage        `yaml:"storage"`
	Kinds    []Kind           `yaml:"kinds"`
}

// Token is one placeholder type with its validation rule.
type Token struct {
	Pattern  string   `yaml:"pattern"`
	Reserved []string `yaml:"reserved"`
	Doc      string   `yaml:"doc"`
}

// Subject is one subject pattern.
type Subject struct {
	Name      string `yaml:"name"`
	Pattern   string `yaml:"pattern"`
	Account   string `yaml:"account"`
	Direction string `yaml:"direction"`
	Payload   string `yaml:"payload"`
	Retention string `yaml:"retention"`
	Doc       string `yaml:"doc"`
}

// Storage is a JetStream stream or KV bucket.
type Storage struct {
	Name      string   `yaml:"name"`
	Type      string   `yaml:"type"`
	Where     string   `yaml:"where"`
	Subjects  []string `yaml:"subjects"`
	Key       string   `yaml:"key"`
	Retention string   `yaml:"retention"`
}

// Kind maps a kind token to the full name of its payload message type,
// e.g. thalmesh.app.v1.AssistantAsk.
type Kind struct {
	Kind    string `yaml:"kind"`
	Message string `yaml:"message"`
}

// Segment is one dot-separated part of a pattern: a literal or a placeholder.
type Segment struct {
	Literal string
	Token   string
}

func main() {
	in := flag.String("in", "subjects.yaml", "subjects.yaml path")
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	spec, err := load(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "subjectgen:", err)
		os.Exit(1)
	}
	outputs := map[string]string{
		"go/subjects/subjects.gen.go":              goFile(spec),
		"go/kinds/kinds.gen.go":                    goKindsFile(spec),
		"csharp/Thalmesh.Messaging/Subjects.g.cs":  csSubjects(spec),
		"csharp/Thalmesh.Messaging/Kinds.g.cs":     csKinds(spec),
		"Sources/ThalmeshMessaging/Subjects.swift": swiftSubjects(spec),
		"Sources/ThalmeshMessaging/Kinds.swift":    swiftKinds(spec),
	}
	for rel, content := range outputs {
		path := filepath.Join(*root, rel)
		if strings.HasSuffix(rel, ".go") {
			formatted, err := format.Source([]byte(content))
			if err != nil {
				fmt.Fprintln(os.Stderr, "subjectgen: gofmt:", err)
				os.Exit(1)
			}
			content = string(formatted)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "subjectgen:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "subjectgen:", err)
			os.Exit(1)
		}
	}
}

func load(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var spec Spec
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&spec); err != nil {
		return nil, err
	}
	return &spec, validate(&spec)
}

func validate(spec *Spec) error {
	if spec.Version != 1 {
		return fmt.Errorf("unsupported version %d", spec.Version)
	}
	for name, tok := range spec.Tokens {
		if !strings.HasPrefix(tok.Pattern, "^") || !strings.HasSuffix(tok.Pattern, "$") {
			return fmt.Errorf("token %s: pattern must be anchored with ^ and $", name)
		}
	}
	for _, s := range spec.Subjects {
		for _, seg := range segments(s.Pattern) {
			if seg.Token != "" && spec.Tokens[seg.Token].Pattern == "" {
				return fmt.Errorf("subject %s: unknown token %q", s.Name, seg.Token)
			}
		}
	}
	kindRE, err := regexp.Compile(spec.Tokens["kind"].Pattern)
	if err != nil {
		return fmt.Errorf("kind pattern: %w", err)
	}
	seen := map[string]bool{}
	for _, k := range spec.Kinds {
		if seen[k.Kind] {
			return fmt.Errorf("duplicate kind %s", k.Kind)
		}
		seen[k.Kind] = true
		if !kindRE.MatchString(k.Kind) {
			return fmt.Errorf("kind %q does not match the kind token pattern", k.Kind)
		}
		if !messageRE.MatchString(k.Message) {
			return fmt.Errorf("kind %s: message %q is not thalmesh.[<name>.]vN.<Type>", k.Kind, k.Message)
		}
	}
	return nil
}

// segments splits a pattern such as "{scope}.node.{mailbox}.in".
func segments(pattern string) []Segment {
	var out []Segment
	for _, p := range strings.Split(pattern, ".") {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			out = append(out, Segment{Token: p[1 : len(p)-1]})
		} else {
			out = append(out, Segment{Literal: p})
		}
	}
	return out
}

// params lists the placeholders of a pattern in order.
func params(pattern string) []string {
	var out []string
	for _, seg := range segments(pattern) {
		if seg.Token != "" {
			out = append(out, seg.Token)
		}
	}
	return out
}

// endsWithKind reports whether a pattern's last segment is {kind}, so an
// "All" wildcard variant (trailing ">") makes sense.
func endsWithKind(pattern string) bool {
	segs := segments(pattern)
	return len(segs) > 0 && segs[len(segs)-1].Token == "kind"
}

func tokenNames(spec *Spec) []string {
	names := make([]string, 0, len(spec.Tokens))
	for n := range spec.Tokens {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// camel turns snake_case or dotted words into UpperCamelCase.
func camel(s string) string {
	var b strings.Builder
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return r == '_' || r == '.' || r == '-' }) {
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}

// lowerCamel is camel with a lower-case first letter.
func lowerCamel(s string) string {
	c := camel(s)
	return strings.ToLower(c[:1]) + c[1:]
}

// messageRE matches full message names in thalmesh packages:
// thalmesh.v1.DeliveryAck, thalmesh.app.v1.AssistantAsk.
var messageRE = regexp.MustCompile(`^thalmesh(\.[a-z][a-z0-9]*)*\.v[0-9]+\.[A-Z][A-Za-z0-9]*$`)

// protoPackage splits a full message name into its package and type name.
func protoPackage(full string) (pkg, typ string) {
	i := strings.LastIndex(full, ".")
	return full[:i], full[i+1:]
}

// middle returns the package segments between "thalmesh" and the version,
// e.g. ["app"] for thalmesh.app.v1.
func middle(pkg string) (parts []string, version string) {
	segs := strings.Split(pkg, ".")
	return segs[1 : len(segs)-1], segs[len(segs)-1]
}

// goAlias is the Go package name for a proto package: thalmeshappv1.
func goAlias(pkg string) string {
	return strings.ReplaceAll(pkg, ".", "")
}

// csType is the fully qualified C# type: global::Thalmesh.Messaging.App.V1.X.
func csType(full string) string {
	pkg, typ := protoPackage(full)
	parts, version := middle(pkg)
	ns := "Thalmesh.Messaging"
	for _, p := range parts {
		ns += "." + camel(p)
	}
	return "global::" + ns + "." + camel(version) + "." + typ
}

// swiftType is the Swift type with its swift_prefix: TMAppAssistantAsk.
func swiftType(full string) string {
	pkg, typ := protoPackage(full)
	parts, _ := middle(pkg)
	prefix := "TM"
	for _, p := range parts {
		prefix += camel(p)
	}
	return prefix + typ
}
