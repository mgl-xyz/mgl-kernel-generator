package render

import "testing"

func TestCompressExcessiveBlankLines(t *testing.T) {
	t.Parallel()

	const in = "  Object.assign(form.value, res.r_data);\n" +
		"  \n" +
		"  \n" +
		"  \n" +
		"  dialog.visible = true;\n"

	got := compressExcessiveBlankLines(in)
	want := "  Object.assign(form.value, res.r_data);\n  dialog.visible = true;\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUnwrapVelocityLiterals(t *testing.T) {
	t.Parallel()

	got := unwrapVelocityLiterals(`proxy?.#[[$modal]]#.msgSuccess("ok")`)
	want := `proxy?.$modal.msgSuccess("ok")`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompressExcessiveBlankLinesKeepsIntentionalBlank(t *testing.T) {
	t.Parallel()

	const in = "const a = 1;\n\nconst b = 2;\n"
	got := compressExcessiveBlankLines(in)
	if got != in {
		t.Fatalf("got %q, want %q", got, in)
	}
}
