package stringscore

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFirstCharacterSoundexMatch(t *testing.T) {
	require.True(t, firstCharacterSoundexMatch("a", "A"))
	require.True(t, firstCharacterSoundexMatch("Catherine", "Katherine"))
	require.True(t, firstCharacterSoundexMatch("Fone", "Phone"))
	require.True(t, firstCharacterSoundexMatch("Vibe", "Bribe"))
	require.True(t, firstCharacterSoundexMatch("mine", "nine"))

	require.False(t, firstCharacterSoundexMatch("a", ""))
	require.False(t, firstCharacterSoundexMatch("", "A"))
	require.False(t, firstCharacterSoundexMatch("Dave", "Eve"))
}

func TestDisablePhoneticFiltering(t *testing.T) {
	t.Cleanup(ResetEnvConfigForTest)

	search := strings.Fields("ian mckinley")
	indexed := strings.Fields("tian xiang 7")

	t.Setenv("DISABLE_PHONETIC_FILTERING", "no")
	ReloadEnvConfig()
	score := BestPairsJaroWinkler(search, indexed)
	require.InDelta(t, 0.00, score, 0.01)

	// Disable filtering (force the compare)
	t.Setenv("DISABLE_PHONETIC_FILTERING", "yes")
	ReloadEnvConfig()

	score = BestPairsJaroWinkler(search, indexed)
	require.InDelta(t, 0.544, score, 0.01)
}

func TestGetPhoneticClass(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected rune
	}{
		{name: "empty", input: "", expected: ' '},
		{name: "vowel", input: "Eve", expected: 'A'},
		{name: "lowercase mapped", input: "phone", expected: 'B'},
		{name: "unmapped letter", input: "Lee", expected: 'L'},
		{name: "leading digit", input: "7 Eleven", expected: '7'},
		{name: "leading space", input: " Eve", expected: ' '},
		{name: "multibyte first rune", input: "élan", expected: 'É'},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, getPhoneticClass(tc.input))
		})
	}
}
