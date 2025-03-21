package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Method struct {
	Name, Return, Access string
	Flags                []string
	Print                []string
}
type Class struct {
	Name    string
	Methods []Method
}
type Language struct {
	Print, End string
	Grouped    bool
}

var languages = map[string]Language{"cpp": {"printf", ";", true}}

func (l Language) Compile(c Class) string {
	var b strings.Builder
	fmt.Fprintf(&b, "class %s {\n", c.Name)
	for _, m := range c.Methods {
		access := m.Access
		if access != "" {
			if l.Grouped {
				fmt.Fprintf(&b, "%s:\n", access)
				access = ""
			} else {
				access += " "
			}
		}
		flags := []string{}
		abstract := false
		constant := ""
		for _, f := range m.Flags {
			if f == "const" && l.Grouped {
				constant = " const"
				continue
			}
			if f == "abstract" {
				abstract = true
			}
			flags = append(flags, f+" ")
		}
		fmt.Fprintf(&b, "    %s%s%s %s()%s", access, strings.Join(flags, ""), m.Return, m.Name, constant)
		if abstract {
			b.WriteString(";\n")
			continue
		}
		b.WriteString(" {\n")
		for _, s := range m.Print {
			fmt.Fprintf(&b, "        %s(%s);\n", l.Print, strconv.Quote(s))
		}
		b.WriteString("    }\n")
	}
	return b.String() + "}" + l.End + "\n"
}
func main() {
	k := "cpp"
	if len(os.Args) > 1 {
		k = os.Args[1]
	}
	l, ok := languages[k]
	if !ok {
		fmt.Fprintln(os.Stderr, "Unavailable language:", k)
		os.Exit(1)
	}
	c := Class{Name: "MyClass"}
	for i, a := range []string{"public", "private", "public", "public"} {
		m := Method{Name: fmt.Sprintf("testFunc%d", i+1), Return: "void", Access: a}
		if i > 0 {
			m.Flags = []string{"static"}
		}
		if i == 3 {
			m.Print = []string{"Hello, world!"}
		}
		c.Methods = append(c.Methods, m)
	}
	fmt.Print(l.Compile(c))
}
