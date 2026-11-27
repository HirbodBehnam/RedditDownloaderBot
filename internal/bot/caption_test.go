package bot

import "testing"

func TestMediaCaption(t *testing.T) {
	oldCaptions, oldLink := disableCaptions, disableIncludeLinkInCaption
	t.Cleanup(func() { disableCaptions, disableIncludeLinkInCaption = oldCaptions, oldLink })

	const link = "https://redd.it/example"
	for _, tc := range []struct {
		disableCaptions bool
		disableLink     bool
		want            string
	}{
		{false, false, "a\\_b\n\n[🔗 Link](" + link + ")"},
		{false, true, "a\\_b"},
		{true, false, ""},
		{true, true, ""},
	} {
		disableCaptions, disableIncludeLinkInCaption = tc.disableCaptions, tc.disableLink
		if got := mediaCaption("a_b", link); got != tc.want {
			t.Errorf("disableCaptions=%t disableLink=%t: got %q, want %q", tc.disableCaptions, tc.disableLink, got, tc.want)
		}
	}
}
