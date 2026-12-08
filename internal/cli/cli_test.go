package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCommandLineThatCannotBeRun(t *testing.T) {
	for _, c := range []struct {
		args       []string
		says, hint string
	}{
		{[]string{"check", "--frmat", "json"}, `"--frmat"`, "check takes --format text|json and -C <dir>."},
		{nil, "no command given", "The commands are: check, profile check."},
		{[]string{"nosuch"}, `"nosuch"`, "The commands are: check, profile check."},
	} {
		var out, errs bytes.Buffer
		status := Main(append([]string{"bondstone"}, c.args...), &out, &errs)
		if status != 3 || out.Len() != 0 {
			t.Errorf("%v: exit status %d, standard output %q; want 3 and nothing", c.args, status, out.String())
		}
		if !strings.Contains(errs.String(), c.says) || !strings.Contains(errs.String(), "Hint: "+c.hint+"\n") {
			t.Errorf("%v: standard error %q", c.args, errs.String())
		}
	}
}
