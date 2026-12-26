package php_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Any character that cannot be part of a name ends the closing tag of a
// heredoc or nowdoc (PHP 7.3).
//
// Reference: https://wiki.php.net/rfc/flexible_heredoc_nowdoc_syntaxes
func TestHeredocCloser(t *testing.T) {
	for _, src := range []string{
		"<?php $a = [<<<HTML\n  <b>$x</b>\n  HTML];",
		"<?php $a = [<<<'A'\n x\n A => 1, 'k' => <<<B\n {$y}\n B];",
		"<?php $a = <<<SQL\nselect 1\nSQL . PHP_EOL;",
		"<?php $a = <<<SQL\nselect 1\nSQL.PHP_EOL;",
		"<?php f(<<<SQL\nselect $x\nSQL, 1);",
		"<?php $a = <<<SQL\nSQLite is not the end\n  SQL;",
	} {
		parsePHP(t, src+"\nclass Tail {}\n")
	}
}

// The word of the closing tag is text where it does not begin a line, also
// right after a variable.
func TestHeredocTagInsideLine(t *testing.T) {
	src := "<?php $a = <<<HTML\n  a $type HTML page {$x} HTML; and $y HTML\n  {$z} HTML\n  HTML;\nclass Tail {}\n"
	if tree := parsePHP(t, src); !strings.Contains(tree, "(class_declaration ") {
		t.Errorf("the class after the heredoc is lost: %s", tree)
	}
}

// Each heredoc left an entry in the scanner's saved state, and the tag of an
// open one was lost once they filled it.
func TestManyHeredocs(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php\n")
	for i := 0; i < 250; i++ {
		fmt.Fprintf(&src, "$a%d = <<<A_LONG_HEREDOC_TAG_%d\n text $x\n A_LONG_HEREDOC_TAG_%d;\n", i, i, i)
	}
	parsePHP(t, src.String()+"class Tail {}\n")
}

// Finding out where a line starts takes time in proportion to its length, so
// a line that repeats the tag must not ask for it at every one.
func TestHeredocRepeatedTagIsLinear(t *testing.T) {
	for _, part := range []string{"$x TAG ", "{$x} TAG "} {
		start := time.Now()
		parsePHP(t, "<?php $a = <<<TAG\n"+strings.Repeat(part, 40000)+"x\nTAG;\nclass Tail {}\n")
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Errorf("%q repeated took %v", part, elapsed)
		}
	}
}
