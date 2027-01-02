package search_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/moov-io/watchman/internal/stringscore"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

func TestSimilarityScore_StringEmbeddingRanking(t *testing.T) {
	text := search.SimilarityScore{
		RankedBy:     search.RankedByEmbeddings,
		RankingScore: 0.91,
		FinalScore:   0.69,
	}.String()
	require.Contains(t, text, "ranking  0.9100  embeddings")
	require.Contains(t, text, "similarity  0.6900  similarity diagnostic")
	require.NotContains(t, text, "Jaro-Winkler")
	require.NotContains(t, text, "match  0.6900")
}

func TestNameDebug_FromJSON(t *testing.T) {
	query := readEntity(t, "1-query.json").Normalize()
	index := readEntity(t, "1-index.json").Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	// Exact alternate "Mohamed SALEM" — same name-only score as an exact primary.
	require.InDelta(t, 0.812, got.FinalScore, 0.001)

	require.NotNil(t, got.Name)
	require.True(t, got.Name.Exact)
	require.Equal(t, "primary", got.Name.QueryName)
	require.Equal(t, "alt", got.Name.IndexName)
	require.Equal(t, "Mohamed Salem", got.Name.Query.Original)
	require.Equal(t, []string{"mohamed", "salem"}, got.Name.Query.Tokens)
	require.Equal(t, index.Name, got.Name.Index.Original)
	require.Equal(t, "Mohamed SALEM", got.Name.Index.Compared)
	require.Equal(t, "Mohamed SALEM", nameStageValue(got.Name.Index, "compared"))
	require.Equal(t, "mohamed salem", nameStageValue(got.Name.Index, "normalize"))
	require.NotContains(t, nameStageValue(got.Name.Index, "normalize"), "rahman")
	require.Greater(t, stageIndex(got.Name.Index, "normalize"), stageIndex(got.Name.Index, "compared"))
	require.NotEmpty(t, got.Name.Pairs)
	require.NotEmpty(t, got.Name.Steps)
	requireTokenPairsMatchExplain(t, got)
	require.Greater(t, got.Name.Score, 0.0)
	require.InDelta(t, got.Name.Score, got.Name.Steps[len(got.Name.Steps)-1].Score, 0.0001)

	require.NotEmpty(t, got.Steps)
	require.Equal(t, "base", got.Steps[0].Stage)
	require.InDelta(t, got.FinalScore, got.Steps[len(got.Steps)-1].Score, 0.0001)

	text := got.String()
	require.Contains(t, text, "match")
	require.Contains(t, text, "mohamed")
	require.Contains(t, text, "token-pairs")
	require.Contains(t, text, "name-only")
	require.Contains(t, text, "compared")
	require.NotContains(t, text, "search.ScorePiece")
	indexText := nameSideBlock(text, "index")
	require.Greater(t, strings.Index(indexText, "compared"), -1)
	require.Less(t, strings.Index(indexText, "compared"), strings.Index(indexText, "normalize"))

	raw, err := json.Marshal(got)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"pairs"`)
	require.Contains(t, string(raw), `"token-pairs"`)
	require.Contains(t, string(raw), `"name-only"`)
	t.Log("\n" + text)
}

func TestNameDebug_CombinedShortTokens(t *testing.T) {
	query := search.Entity[search.Value]{Name: "JSC ARGUMENT", Type: search.EntityBusiness}.Normalize()
	index := search.Entity[search.Value]{Name: "JSCARGUMENT", Type: search.EntityBusiness}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)
	require.Equal(t, []string{"jsc", "argument"}, got.Name.Query.Tokens)
	require.Equal(t, []string{"jscargument"}, got.Name.Index.Tokens)
	require.Equal(t, []string{"jscargument"}, got.Name.Query.Combined)
	require.Empty(t, got.Name.Index.Combined)
	require.Equal(t, []search.TokenPair{{Query: "jscargument", Index: "jscargument", Score: 1}}, got.Name.Pairs)
	requireTokenPairsMatchExplain(t, got)
	require.Contains(t, got.Name.Steps[0].Reason, "concatenated short tokens")

	text := got.String()
	queryText := nameSideBlock(text, "query")
	require.Contains(t, queryText, "tokens         [jsc argument]")
	require.Contains(t, queryText, "combined       [jscargument]")
	require.Less(t, strings.Index(queryText, "tokens"), strings.Index(queryText, "combined"))
	require.Contains(t, text, "jscargument      ↔ jscargument")
	t.Log("\n" + text)
}

func TestNameDebug_ExactPrepared(t *testing.T) {
	query := search.Entity[search.Value]{Name: "AEROCARIBBEAN AIRLINES", Type: search.EntityBusiness}.Normalize()
	index := search.Entity[search.Value]{Name: "Aerocaribbean Airlines", Type: search.EntityBusiness}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)
	require.True(t, got.Name.Exact)
	require.InDelta(t, 1.0, got.Name.Score, 0.0001)
	require.Equal(t, "exact-prepared", got.Name.Steps[0].Stage)
	require.NotEmpty(t, got.Name.Pairs)
	for _, pair := range got.Name.Pairs {
		require.Equal(t, pair.Query, pair.Index)
		require.InDelta(t, 1.0, pair.Score, 0.0001)
	}
}

func TestNameDebug_HistoricalAndPrepareTrace(t *testing.T) {
	query := search.Entity[search.Value]{
		Name: "Ocean Pioneer (ex-Cape Diamond)",
		Type: search.EntityVessel,
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "Cape Diamond",
		Type: search.EntityVessel,
	}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)
	require.True(t, got.Name.Historical)
	require.False(t, got.Name.Exact)
	require.Equal(t, "historical", got.Name.QueryName)
	require.Equal(t, "primary", got.Name.IndexName)
	require.Equal(t, "Ocean Pioneer (ex-Cape Diamond)", got.Name.Query.Original)
	require.Equal(t, "Cape Diamond", got.Name.Query.Compared)
	require.Equal(t, []string{"cape", "diamond"}, got.Name.Query.Tokens)

	require.Contains(t, nameStages(got.Name.Query), "former-names")
	require.Contains(t, nameStages(got.Name.Query), "extracted")
	require.Equal(t, "Cape Diamond", nameStageValue(got.Name.Query, "compared"))
	require.Equal(t, "cape diamond", nameStageValue(got.Name.Query, "normalize"))
	require.Less(t, stageIndex(got.Name.Query, "extracted"), stageIndex(got.Name.Query, "compared"))
	require.Less(t, stageIndex(got.Name.Query, "compared"), stageIndex(got.Name.Query, "normalize"))
	requireTokenPairsMatchExplain(t, got)
	text := got.String()
	require.Contains(t, text, "historical")
	require.Contains(t, text, "Cape Diamond")
	queryText := nameSideBlock(text, "query")
	require.Less(t, strings.Index(queryText, "compared"), strings.Index(queryText, "normalize"))
	t.Log("\n" + text)
}

func TestNameDebug_PartyLabelPrepareTrace(t *testing.T) {
	query := search.Entity[search.Value]{
		Name: "SHIPPER: Ocean Pioneer Ltd.",
		Type: search.EntityBusiness,
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "Ocean Pioneer Limited",
		Type: search.EntityBusiness,
	}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)
	require.Equal(t, "SHIPPER: Ocean Pioneer Ltd.", got.Name.Query.Original)
	require.Empty(t, got.Name.Query.Compared)

	require.Contains(t, nameStages(got.Name.Query), "party-labels")
	require.Contains(t, nameStages(got.Name.Index), "legal-forms")
	requireTokenPairsMatchExplain(t, got)
	text := got.String()
	require.Contains(t, text, "party-labels")
	require.Contains(t, text, "legal-forms")
	t.Log("\n" + text)
}

func TestNameDebug_UnmatchedTokens(t *testing.T) {
	query := search.Entity[search.Value]{
		Name: "John Smith",
		Type: search.EntityPerson,
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "John Adams",
		Type: search.EntityPerson,
	}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)

	var unmatchedQuery, unmatchedIndex string
	for _, pair := range got.Name.Pairs {
		if pair.Query == "" {
			unmatchedIndex = pair.Index
		}
		if pair.Index == "" {
			unmatchedQuery = pair.Query
		}
	}
	require.Equal(t, "smith", unmatchedQuery)
	require.Equal(t, "adams", unmatchedIndex)
	requireTokenPairsMatchExplain(t, got)
	require.Less(t, got.Name.Steps[0].Score, 1.0)

	text := got.String()
	require.Contains(t, text, "unmatched query  smith")
	require.Contains(t, text, "unmatched index  adams")
}

func TestNameDebug_SkipsEmptyExtractedFormerName(t *testing.T) {
	query := search.Entity[search.Value]{
		Name: "Ocean Pioneer (ex-!!!) (ex-Cape Diamond)",
		Type: search.EntityVessel,
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "Cape Diamond",
		Type: search.EntityVessel,
	}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)
	require.Equal(t, "Cape Diamond", got.Name.Query.Compared)
	require.Equal(t, "Cape Diamond", nameStageValue(got.Name.Query, "extracted"))
	require.NotContains(t, nameStageValue(got.Name.Query, "extracted"), "!")
	requireTokenPairsMatchExplain(t, got)
}

func TestNameDebug_RecastPreservesOriginalPrepareType(t *testing.T) {
	query := search.Entity[search.Value]{
		Name: "John Smith Limited",
		Type: search.EntityPerson,
		Person: &search.Person{
			Name: "John Smith Limited",
		},
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "John Smith Limited",
		Type: search.EntityBusiness,
		Business: &search.Business{
			Name: "John Smith Limited",
		},
	}.Normalize()

	require.Contains(t, query.PreparedFields.Name, "limited")
	require.NotContains(t, index.PreparedFields.Name, "limited")

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)
	require.Equal(t, query.PreparedFields.Name, got.Name.Query.Prepared)
	require.NotContains(t, nameStages(got.Name.Query), "legal-forms")
	require.Contains(t, nameStages(got.Name.Index), "legal-forms")
	requireTokenPairsMatchExplain(t, got)
}

func TestNameDebug_FewMatchingTermsReasonIsAggregate(t *testing.T) {
	query := search.Entity[search.Value]{
		Name: "John Smith",
		Type: search.EntityPerson,
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "John Smith Alpha Bravo Charlie Delta Echo Foxtrot Golf Hotel",
		Type: search.EntityPerson,
	}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.NotNil(t, got.Name)

	var few *search.ScoreStep
	for i := range got.Name.Steps {
		if got.Name.Steps[i].Stage == "few-matching-terms" {
			few = &got.Name.Steps[i]
			break
		}
	}
	require.NotNil(t, few, "unmatched index tokens should infer too few matching terms from the aggregate score")
	require.Contains(t, few.Reason, "aggregate token-pair score")
	require.NotContains(t, few.Reason, "term-match threshold")
	require.Contains(t, got.String(), "few-matching-terms")
	requireTokenPairsMatchExplain(t, got)
}

func TestNameDebug_IdentifierOnly(t *testing.T) {
	query := search.Entity[search.Value]{
		Type: search.EntityBusiness,
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "XBT", Address: "12VrYZgS1nmf9KHHped24xBb1aLLRpV2cT"},
		},
	}.Normalize()
	index := search.Entity[search.Value]{
		Name: "SUEX OTC, S.R.O.",
		Type: search.EntityBusiness,
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "XBT", Address: "12VrYZgS1nmf9KHHped24xBb1aLLRpV2cT"},
		},
	}.Normalize()

	got := search.DebugSimilarityWithOpts(nil, query, index, search.SimilarityOpts{})
	require.InDelta(t, search.Similarity(query, index), got.FinalScore, 0.0001)
	require.InDelta(t, 1.0, got.FinalScore, 0.0001)
	require.Nil(t, got.Name)
	require.NotEmpty(t, got.Steps)
	require.Equal(t, "exact-override", got.Steps[len(got.Steps)-1].Stage)
	require.NotContains(t, got.String(), "search.ScorePiece")
}

func requireTokenPairsMatchExplain(t *testing.T, got search.SimilarityScore) {
	t.Helper()
	require.NotNil(t, got.Name)
	require.NotEmpty(t, got.Name.Steps)
	if got.Name.Steps[0].Stage == "exact-prepared" {
		return
	}
	require.Equal(t, "token-pairs", got.Name.Steps[0].Stage)
	require.Contains(t, got.Name.Steps[0].Reason, "weighted average of pair scores")
	require.Contains(t, got.Name.Steps[0].Reason, "unmatched index tokens")
	expl := stringscore.ExplainBestPairCombinationJaroWinkler(got.Name.Query.Tokens, got.Name.Index.Tokens, stringscore.DefaultScoringConfig())
	require.InDelta(t, expl.Score, got.Name.Steps[0].Score, 1e-12)
}

func nameStages(side search.NameSide) string {
	var stages []string
	for _, step := range side.Steps {
		stages = append(stages, step.Stage)
	}
	return strings.Join(stages, ",")
}

func nameStageValue(side search.NameSide, stage string) string {
	for _, step := range side.Steps {
		if step.Stage == stage {
			return step.Value
		}
	}
	return ""
}

func stageIndex(side search.NameSide, stage string) int {
	for i, step := range side.Steps {
		if step.Stage == stage {
			return i
		}
	}
	return -1
}

func nameSideBlock(text, label string) string {
	marker := "  " + label + "  "
	start := strings.Index(text, marker)
	if start < 0 {
		return ""
	}
	rest := text[start:]
	for _, endMark := range []string{"\n  pairs", "\n  name steps", "\nscore steps"} {
		if i := strings.Index(rest, endMark); i >= 0 {
			return rest[:i]
		}
	}
	return rest
}
