package cmdguard

import "testing"

func TestDecideParserSyntaxForms(t *testing.T) {
	denied := []string{
		"bash <<EOF\nsudo ls\nEOF",
		"bash <<-EOF\n\tsudo ls\n\tEOF",
		`bash <<< "sudo ls"`,
		"cat <(sudo ls)",
		`echo "$(sudo ls)"`,
		"echo `sudo ls`",
		`echo "a \" $(sudo ls)"`,
		"echo 'unterminated",
		`echo "unterminated`,
		"echo $(ls",
		"echo `ls",
		"echo $'abc",
		"echo ${x",
		"echo $(echo 'x)",
		`echo $(echo "x)`,
	}
	for _, c := range denied {
		if d := Decide(testDeny, c); !d.Denied {
			t.Errorf("Decide(%q) allowed, want denied", c)
		}
	}
	allowed := []string{
		"cat <<-EOF\n\tbody\n\tEOF",
		"cat <<EOF\nsudo not a command\nEOF",
		`cat <<< "hi"`,
		"ls 2>&1",
		"ls &> out.txt",
		"ls >| out.txt",
		"ls 2>/dev/null",
		"diff <(ls) >(cat)",
		"# only a comment",
		"ls # sudo in a comment",
		`echo $'a\'b'`,
		"echo ${HOME}/x",
		`echo "q \" \\ \$x \` + "`" + `"`,
		"echo a\\\nb",
		"echo trailing $",
		"echo \"line\\\ncontinued\"",
		"echo 'single' \"double\" plain",
	}
	for _, c := range allowed {
		if d := Decide(testDeny, c); d.Denied {
			t.Errorf("Decide(%q) denied (%s), want allowed", c, d.Reason)
		}
	}
}

func TestParseHelpersBranches(t *testing.T) {
	if allDigits("") || allDigits("12a") || !allDigits("123") {
		t.Fatal("allDigits: empty and non-digit strings are false, digits true")
	}
	if baseName("/usr/bin/bash") != "bash" || baseName("bash") != "bash" {
		t.Fatal("baseName must strip the directory part and keep a bare name")
	}
	// A shell run by path still has its heredoc body scanned (baseName path).
	if p, err := parse("/bin/bash <<< 'ls'"); err != nil || len(p.subs) != 1 {
		t.Fatalf("herestring to /bin/bash: %+v %v", p, err)
	}
}

func TestParseDoubleQuoteEscapes(t *testing.T) {
	cases := map[string]string{
		`echo "a\"b"`:     `a"b`,
		`echo "a\\b"`:     `a\b`,
		"echo \"a\\\nb\"": "ab",
		`echo "a\xb"`:     `a\xb`,
		"echo \"a`ls`b\"": "",
	}
	for in, want := range cases {
		p, err := parse(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if want == "" {
			continue
		}
		if got := p.words[len(p.words)-1]; got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
	for _, in := range []string{`echo "a\`, `echo "$(ls"`, "echo \"`ls\""} {
		if _, err := parse(in); err == nil {
			t.Errorf("%q: want unterminated error", in)
		}
	}
}
