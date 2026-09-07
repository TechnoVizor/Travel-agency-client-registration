// Package langdetect wraps whatlanggo to return an ISO 639-1 code for a
// piece of text, or "" when the guess is too weak to act on.
package langdetect

import "github.com/abadojack/whatlanggo"

// Code returns the ISO 639-1 language code for text (e.g. "en", "ru"), or
// "" when detection isn't confident enough to be worth surfacing a
// "translate this" affordance. Short or ambiguous text lands here, which is
// the safe outcome: a missed foreign review just shows no button, while a
// misdetected English one showing "Translate" would be worse.
func Code(text string) string {
	info := whatlanggo.Detect(text)
	code := info.Lang.Iso6391()
	if code == "" {
		return ""
	}
	if info.IsReliable() || info.Confidence >= 0.5 {
		return code
	}
	return ""
}
