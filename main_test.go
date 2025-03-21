package main

import (
	"strings"
	"testing"
)

func TestClass(t *testing.T) {
	for k, l := range languages {
		s := l.Compile(Class{"Demo", []Method{{"Run", "void", "public", []string{"static"}, []string{"hello"}}}})
		if !strings.Contains(s, l.Print+"(\"hello\");") || !strings.HasSuffix(s, "}"+l.End+"\n") {
			t.Error(k, s)
		}
	}
}
