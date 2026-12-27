package main

import (
	"fmt"
	"strings"
)

func swiftSubjects(spec *Spec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n\n", header)
	b.WriteString("/// A value that is not a valid subject token.\n")
	b.WriteString("public struct TMSubjectError: Error, Equatable, Sendable {\n    public let token: String\n    public let value: String\n}\n\n")
	b.WriteString("/// Builds the NATS subjects of thalmesh. Invalid tokens throw ``TMSubjectError``.\n")
	b.WriteString("public enum TMSubjects {\n")
	fmt.Fprintf(&b, "    /// The version of subjects.yaml this file was generated from.\n    public static let schemaVersion = %d\n\n", spec.Version)
	for _, name := range tokenNames(spec) {
		swiftToken(&b, name, spec.Tokens[name])
	}
	for _, s := range spec.Subjects {
		swiftSubject(&b, s, false)
		if endsWithKind(s.Pattern) {
			swiftSubject(&b, s, true)
		}
	}
	for _, st := range spec.Storage {
		swiftStorage(&b, st)
	}
	b.WriteString("    private static func require(_ ok: Bool, _ token: String, _ value: String) throws {\n")
	b.WriteString("        if !ok {\n            throw TMSubjectError(token: token, value: value)\n        }\n    }\n}\n")
	return b.String()
}

func swiftToken(b *strings.Builder, name string, tok Token) {
	c := camel(name)
	// Swift 5 language mode: a static Regex is fine (Regex is not Sendable,
	// which Swift 6 mode would flag).
	fmt.Fprintf(b, "    private static let %sRegex = try! Regex(#\"%s\"#)\n\n", lowerCamel(name), tok.Pattern)
	fmt.Fprintf(b, "    /// Checks a %s token. %s\n", name, tok.Doc)
	fmt.Fprintf(b, "    public static func isValid%s(_ value: String) -> Bool {\n", c)
	fmt.Fprintf(b, "        guard value.wholeMatch(of: %sRegex) != nil else {\n            return false\n        }\n", lowerCamel(name))
	if len(tok.Reserved) == 0 {
		b.WriteString("        return true\n    }\n\n")
		return
	}
	quoted := make([]string, len(tok.Reserved))
	for i, r := range tok.Reserved {
		quoted[i] = fmt.Sprintf("%q", r)
	}
	fmt.Fprintf(b, "        return ![%s].contains(value)\n    }\n\n", strings.Join(quoted, ", "))
}

// swiftInterp turns "{scope}.node.{mailbox}.in" into "\(scope).node.\(mailbox).in".
func swiftInterp(pattern string) string {
	r := strings.NewReplacer("{", `\(`, "}", ")")
	return r.Replace(pattern)
}

func swiftSubject(b *strings.Builder, s Subject, all bool) {
	ps := params(s.Pattern)
	fn := lowerCamel(s.Name)
	pattern := s.Pattern
	if all {
		ps = ps[:len(ps)-1]
		fn += "All"
		pattern = strings.TrimSuffix(pattern, "{kind}") + ">"
	}
	if len(ps) == 0 {
		fmt.Fprintf(b, "    /// The subject `%s`. %s\n    public static let %s = %q\n\n", pattern, s.Doc, fn, pattern)
		return
	}
	fmt.Fprintf(b, "    /// Builds `%s`. %s\n", pattern, s.Doc)
	args := make([]string, len(ps))
	for i, p := range ps {
		args[i] = p + ": String"
	}
	fmt.Fprintf(b, "    public static func %s(%s) throws -> String {\n", fn, strings.Join(args, ", "))
	for _, p := range ps {
		fmt.Fprintf(b, "        try require(isValid%s(%s), %q, %s)\n", camel(p), p, p, p)
	}
	fmt.Fprintf(b, "        return \"%s\"\n    }\n\n", swiftInterp(pattern))
}

func swiftStorage(b *strings.Builder, st Storage) {
	prefix := "bucket"
	if st.Type == "stream" {
		prefix = "stream"
	}
	name := camel(strings.ToLower(st.Name))
	fmt.Fprintf(b, "    /// The %s %s (%s; %s).\n", st.Type, st.Name, st.Where, st.Retention)
	fmt.Fprintf(b, "    public static let %s%s = %q\n\n", prefix, name, st.Name)
	if len(st.Subjects) == 0 {
		return
	}
	ps := params(st.Subjects[0])
	args := make([]string, len(ps))
	for i, p := range ps {
		args[i] = p + ": String"
	}
	fmt.Fprintf(b, "    /// The subjects the %s stream captures.\n", st.Name)
	fmt.Fprintf(b, "    public static func %sSubjects(%s) throws -> [String] {\n", lowerCamel(strings.ToLower(st.Name)), strings.Join(args, ", "))
	for _, p := range ps {
		fmt.Fprintf(b, "        try require(isValid%s(%s), %q, %s)\n", camel(p), p, p, p)
	}
	quoted := make([]string, len(st.Subjects))
	for i, s := range st.Subjects {
		quoted[i] = fmt.Sprintf("\"%s\"", swiftInterp(s))
	}
	fmt.Fprintf(b, "        return [%s]\n    }\n\n", strings.Join(quoted, ", "))
}

func swiftKinds(spec *Spec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n\nimport Foundation\nimport SwiftProtobuf\n\n", header)
	b.WriteString("/// Message kinds, as in Body.kind and the last tokens of local subjects, and their payload types.\npublic enum TMKinds {\n")
	for _, k := range spec.Kinds {
		fmt.Fprintf(&b, "    /// Kind of ``%s``.\n    public static let %s = %q\n", swiftType(k.Message), lowerCamel(k.Kind), k.Kind)
	}
	b.WriteString("\n    /// Every kind this version knows.\n    public static let all: [String] = [\n")
	for _, k := range spec.Kinds {
		fmt.Fprintf(&b, "        %s,\n", lowerCamel(k.Kind))
	}
	b.WriteString("    ]\n\n")
	b.WriteString("    /// Parses `payload` as the type `kind` names; nil for a kind this version does not know.\n")
	b.WriteString("    public static func decode(kind: String, payload: Data) throws -> (any SwiftProtobuf.Message)? {\n        switch kind {\n")
	for _, k := range spec.Kinds {
		fmt.Fprintf(&b, "        case %s:\n            return try %s(serializedBytes: payload)\n", lowerCamel(k.Kind), swiftType(k.Message))
	}
	b.WriteString("        default:\n            return nil\n        }\n    }\n\n")
	b.WriteString("    /// Names the kind whose payload type `message` is; nil for other types.\n")
	b.WriteString("    public static func of(_ message: any SwiftProtobuf.Message) -> String? {\n        switch message {\n")
	for _, k := range spec.Kinds {
		fmt.Fprintf(&b, "        case is %s:\n            return %s\n", swiftType(k.Message), lowerCamel(k.Kind))
	}
	b.WriteString("        default:\n            return nil\n        }\n    }\n}\n")
	return b.String()
}
