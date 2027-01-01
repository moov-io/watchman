package index

import (
	"context"
	"fmt"
	"testing"

	"github.com/moov-io/watchman/internal/download"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

func TestCorpus_PartitionAndCandidates(t *testing.T) {
	entities := []search.Entity[search.Value]{
		mustNorm(search.Entity[search.Value]{
			Name:     "John Smith",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "1",
			Person:   &search.Person{Name: "John Smith"},
		}),
		mustNorm(search.Entity[search.Value]{
			Name:     "Acme Shipping Limited",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "2",
			Business: &search.Business{Name: "Acme Shipping Limited"},
		}),
		mustNorm(search.Entity[search.Value]{
			Name:     "Other Corp",
			Type:     search.EntityBusiness,
			Source:   search.SourceEUCSL,
			SourceID: "3",
			Business: &search.Business{Name: "Other Corp"},
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "XBT", Address: "abc123"},
			},
		}),
	}

	stats := download.Stats{
		Entities: entities,
		Lists: map[string]int{
			string(search.SourceUSOFAC): 2,
			string(search.SourceEUCSL):  1,
		},
	}

	idx := NewLists(nil)
	idx.Update(stats)
	ctx := context.Background()

	t.Run("GetEntities by source", func(t *testing.T) {
		got, err := idx.GetEntities(ctx, search.SourceUSOFAC)
		require.NoError(t, err)
		require.Len(t, got, 2)
	})

	t.Run("type partition via candidates", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Name:   "Shipping Limited",
			Type:   search.EntityBusiness,
			Source: search.SourceUSOFAC,
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		// Should not include the person or EU entity
		require.Greater(t, cands.Len(), 0)
		for i := 0; i < cands.Len(); i++ {
			c := cands.At(i)
			require.Equal(t, search.EntityBusiness, c.Type)
			require.Equal(t, search.SourceUSOFAC, c.Source)
		}
		// Token "shipping" should hit entity 2
		require.True(t, cands.Len() <= 2)
	})

	t.Run("crypto exact candidate", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type: search.EntityBusiness,
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "XBT", Address: "abc123"},
			},
		})
		// empty source → all sources partition
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "3", cands.At(0).SourceID)
	})

	t.Run("typo falls back to partition", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Name:   "Zzznotatoken",
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		// Full person partition for US OFAC
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "1", cands.At(0).SourceID)
	})

	t.Run("empty type within known source does not scan full corpus", func(t *testing.T) {
		// US OFAC has persons and businesses but no aircraft
		query := mustNorm(search.Entity[search.Value]{
			Name:   "Anything",
			Type:   search.EntityAircraft,
			Source: search.SourceUSOFAC,
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 0, cands.Len(), "empty type partition must not fall back to scoring all entities")
	})

	t.Run("GetEntities empty partition does not leak other sources", func(t *testing.T) {
		// Source is registered in Lists but has no entities in the corpus
		idx.Update(download.Stats{
			Entities: entities,
			Lists: map[string]int{
				string(search.SourceUSOFAC): 2,
				string(search.SourceEUCSL):  1,
				string(search.SourceUKCSL):  0, // listed but empty
			},
		})
		got, err := idx.GetEntities(ctx, search.SourceUKCSL)
		require.NoError(t, err)
		require.Empty(t, got, "empty source partition must not fall back to all entities")
	})

	t.Run("empty source/type does not duplicate all-partition entries", func(t *testing.T) {
		bare := mustNorm(search.Entity[search.Value]{
			Name:     "Bare Entity",
			SourceID: "bare",
			// Source and Type intentionally empty
		})
		idx.Update(download.Stats{
			Entities: []search.Entity[search.Value]{bare},
			Lists:    map[string]int{"": 1},
		})
		impl := idx.(*lists)
		impl.mu.RLock()
		all := impl.corpus.bySourceType[""][""]
		impl.mu.RUnlock()
		require.Equal(t, []int{0}, all, "empty source/type must append entity once to all-partition")
	})

	t.Run("crypto without name tokens does not expand to full partition", func(t *testing.T) {
		idx.Update(stats) // restore multi-entity corpus
		query := mustNorm(search.Entity[search.Value]{
			// No name — only crypto. Must not expand to full business partition.
			Type: search.EntityBusiness,
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "XBT", Address: "abc123"},
			},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "3", cands.At(0).SourceID)
	})

	t.Run("multi-token query intersects from the rarest token", func(t *testing.T) {
		johnSmith := mustNorm(search.Entity[search.Value]{
			Name:     "John Smith",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "js",
			Person:   &search.Person{Name: "John Smith"},
		})
		johnDoe := mustNorm(search.Entity[search.Value]{
			Name:     "John Doe",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "jd",
			Person:   &search.Person{Name: "John Doe"},
		})
		janeSmith := mustNorm(search.Entity[search.Value]{
			Name:     "Jane Smith",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "jas",
			Person:   &search.Person{Name: "Jane Smith"},
		})
		idx.Update(download.Stats{
			Entities: []search.Entity[search.Value]{johnSmith, johnDoe, janeSmith},
			Lists:    map[string]int{string(search.SourceUSOFAC): 3},
		})

		cands, err := idx.SelectCandidates(ctx, mustNorm(search.Entity[search.Value]{
			Name:   "John Smith",
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
		}))
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "js", cands.At(0).SourceID)
	})

	t.Run("misspelled extra token does not drop the matching token", func(t *testing.T) {
		johnSmith := mustNorm(search.Entity[search.Value]{
			Name:     "John Smith",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "js",
			Person:   &search.Person{Name: "John Smith"},
		})
		idx.Update(download.Stats{
			Entities: []search.Entity[search.Value]{johnSmith},
			Lists:    map[string]int{string(search.SourceUSOFAC): 1},
		})

		cands, err := idx.SelectCandidates(ctx, mustNorm(search.Entity[search.Value]{
			Name:   "John Zzznotatoken",
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
		}))
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "js", cands.At(0).SourceID)
	})

	t.Run("legal suffix on the query does not drop a DBA without it", func(t *testing.T) {
		dba := mustNorm(search.Entity[search.Value]{
			Name:     "Ocean Shipping",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "dba",
			Business: &search.Business{Name: "Ocean Shipping"},
		})
		legal := mustNorm(search.Entity[search.Value]{
			Name:     "Ocean Shipping Limited",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "legal",
			Business: &search.Business{Name: "Ocean Shipping Limited"},
		})
		other := mustNorm(search.Entity[search.Value]{
			Name:     "Acme Company Limited",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "other",
			Business: &search.Business{Name: "Acme Company Limited"},
		})
		fillers := make([]search.Entity[search.Value], 0, 16)
		fillers = append(fillers, dba, legal, other)
		// Make "limited" much more common than "ocean"/"shipping" so frequency,
		// not an English suffix list, treats it as optional.
		for i := 0; i < 10; i++ {
			fillers = append(fillers, mustNorm(search.Entity[search.Value]{
				Name:     fmt.Sprintf("Northwind Traders Limited %d", i),
				Type:     search.EntityBusiness,
				Source:   search.SourceUSOFAC,
				SourceID: fmt.Sprintf("f%d", i),
				Business: &search.Business{Name: fmt.Sprintf("Northwind Traders Limited %d", i)},
			}))
		}
		idx.Update(download.Stats{
			Entities: fillers,
			Lists:    map[string]int{string(search.SourceUSOFAC): len(fillers)},
		})

		cands, err := idx.SelectCandidates(ctx, mustNorm(search.Entity[search.Value]{
			Name:   "Ocean Shipping Limited",
			Type:   search.EntityBusiness,
			Source: search.SourceUSOFAC,
		}))
		require.NoError(t, err)
		ids := make([]string, cands.Len())
		for i := 0; i < cands.Len(); i++ {
			ids[i] = cands.At(i).SourceID
		}
		require.ElementsMatch(t, []string{"dba", "legal"}, ids)
	})

	t.Run("common legal-form token in another language is optional too", func(t *testing.T) {
		dba := mustNorm(search.Entity[search.Value]{
			Name:     "Gazprom",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "dba",
			Business: &search.Business{Name: "Gazprom"},
		})
		legal := mustNorm(search.Entity[search.Value]{
			Name:     "OOO Gazprom",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "legal",
			Business: &search.Business{Name: "OOO Gazprom"},
		})
		ents := []search.Entity[search.Value]{dba, legal}
		for i := 0; i < 10; i++ {
			ents = append(ents, mustNorm(search.Entity[search.Value]{
				Name:     fmt.Sprintf("OOO Widget %d", i),
				Type:     search.EntityBusiness,
				Source:   search.SourceUSOFAC,
				SourceID: fmt.Sprintf("w%d", i),
				Business: &search.Business{Name: fmt.Sprintf("OOO Widget %d", i)},
			}))
		}
		idx.Update(download.Stats{
			Entities: ents,
			Lists:    map[string]int{string(search.SourceUSOFAC): len(ents)},
		})

		cands, err := idx.SelectCandidates(ctx, mustNorm(search.Entity[search.Value]{
			Name:   "OOO Gazprom",
			Type:   search.EntityBusiness,
			Source: search.SourceUSOFAC,
		}))
		require.NoError(t, err)
		ids := make([]string, cands.Len())
		for i := 0; i < cands.Len(); i++ {
			ids[i] = cands.At(i).SourceID
		}
		require.ElementsMatch(t, []string{"dba", "legal"}, ids)
	})

	t.Run("disjoint token hits fall back to union", func(t *testing.T) {
		johnDoe := mustNorm(search.Entity[search.Value]{
			Name:     "John Doe",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "jd",
			Person:   &search.Person{Name: "John Doe"},
		})
		janeSmith := mustNorm(search.Entity[search.Value]{
			Name:     "Jane Smith",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "jas",
			Person:   &search.Person{Name: "Jane Smith"},
		})
		idx.Update(download.Stats{
			Entities: []search.Entity[search.Value]{johnDoe, janeSmith},
			Lists:    map[string]int{string(search.SourceUSOFAC): 2},
		})

		cands, err := idx.SelectCandidates(ctx, mustNorm(search.Entity[search.Value]{
			Name:   "John Smith",
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
		}))
		require.NoError(t, err)
		require.Equal(t, 2, cands.Len())
		ids := []string{cands.At(0).SourceID, cands.At(1).SourceID}
		require.ElementsMatch(t, []string{"jd", "jas"}, ids)
	})

	t.Run("name tokens deduped per entity", func(t *testing.T) {
		// Rebuild with an entity that repeats a token across primary and alt names
		dup := mustNorm(search.Entity[search.Value]{
			Name:     "Smith Trading Smith",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "dup",
			Business: &search.Business{
				Name:     "Smith Trading Smith",
				AltNames: []string{"Smith Holdings"},
			},
		})
		idx.Update(download.Stats{
			Entities: []search.Entity[search.Value]{dup},
			Lists:    map[string]int{string(search.SourceUSOFAC): 1},
		})

		cands, err := idx.SelectCandidates(ctx, mustNorm(search.Entity[search.Value]{
			Name:   "Smith",
			Type:   search.EntityBusiness,
			Source: search.SourceUSOFAC,
		}))
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())

		impl := idx.(*lists)
		impl.mu.RLock()
		postings := impl.corpus.nameTokens["smith"]
		impl.mu.RUnlock()
		require.Equal(t, []int{0}, postings, "entity index should appear once per token")
	})
}

func TestCorpus_BlockingKeys(t *testing.T) {
	john := mustNorm(search.Entity[search.Value]{
		Name:     "John Smith",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "j1",
		Person: &search.Person{
			GovernmentIDs: []search.GovernmentID{
				{Type: search.GovernmentIDPassport, Country: "US", Identifier: "1234567890"},
			},
		},
		Addresses: []search.Address{
			{Line1: "541 First St", City: "Anytown", State: "CA", PostalCode: "90210", Country: "US"},
		},
	})
	jane := mustNorm(search.Entity[search.Value]{
		Name:     "Jane Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "j2",
		Person: &search.Person{
			GovernmentIDs: []search.GovernmentID{
				{Type: search.GovernmentIDPassport, Country: "GB", Identifier: "999888777"},
			},
		},
		Addresses: []search.Address{
			{Line1: "10 Downing Street", City: "London", PostalCode: "SW1A 2AA", Country: "GB"},
		},
	})

	idx := NewLists(nil)
	idx.Update(download.Stats{
		Entities: []search.Entity[search.Value]{john, jane},
		Lists:    map[string]int{string(search.SourceUSOFAC): 2},
	})
	ctx := context.Background()

	t.Run("government ID query does not scan the other person", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Person: &search.Person{
				GovernmentIDs: []search.GovernmentID{
					{Type: search.GovernmentIDPassport, Country: "US", Identifier: "1234567890"},
				},
			},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "j1", cands.At(0).SourceID)
	})

	t.Run("address-only query stays in the matching country block", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Addresses: []search.Address{
				{City: "Anytown", State: "CA", PostalCode: "90210", Country: "US"},
			},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "j1", cands.At(0).SourceID)
	})

	t.Run("unknown government ID falls back to the partition", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Person: &search.Person{
				GovernmentIDs: []search.GovernmentID{
					{Type: search.GovernmentIDPassport, Country: "US", Identifier: "0000000000"},
				},
			},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 2, cands.Len(), "no blocking-key hits must not drop recall")
	})
}

func TestCorpus_ExactIdentifiers(t *testing.T) {
	vessel := mustNorm(search.Entity[search.Value]{
		Name:     "Frunze",
		Type:     search.EntityVessel,
		Source:   search.SourceUSOFAC,
		SourceID: "v1",
		Vessel:   &search.Vessel{Name: "Frunze", IMONumber: "9263643", MMSI: "518998343"},
	})
	otherVessel := mustNorm(search.Entity[search.Value]{
		Name:     "Other Ship",
		Type:     search.EntityVessel,
		Source:   search.SourceUSOFAC,
		SourceID: "v2",
		Vessel:   &search.Vessel{Name: "Other Ship", IMONumber: "1111111"},
	})
	aircraft := mustNorm(search.Entity[search.Value]{
		Name:     "EP-GOM",
		Type:     search.EntityAircraft,
		Source:   search.SourceUSOFAC,
		SourceID: "a1",
		Aircraft: &search.Aircraft{Name: "EP-GOM", SerialNumber: "MSN-12345"},
	})
	contact := mustNorm(search.Entity[search.Value]{
		Name:     "Jane Contact",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "p1",
		Person:   &search.Person{Name: "Jane Contact"},
		Contact: search.ContactInfo{
			EmailAddresses: []string{"info@example.com"},
			PhoneNumbers:   []string{"+1-202-555-0100"},
			Websites:       []string{"www.example.com"},
		},
	})
	otherPerson := mustNorm(search.Entity[search.Value]{
		Name:     "John Smith",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "p2",
		Person:   &search.Person{Name: "John Smith"},
	})
	bank := mustNorm(search.Entity[search.Value]{
		Name:      "ONERBANK ZAO",
		Type:      search.EntityBusiness,
		Source:    search.SourceUSOFAC,
		SourceID:  "b1",
		Business:  &search.Business{Name: "ONERBANK ZAO"},
		SwiftBICs: []string{"HNRBBY2X"},
	})
	otherBank := mustNorm(search.Entity[search.Value]{
		Name:         "SME BANK",
		Type:         search.EntityOrganization,
		Source:       search.SourceUSOFAC,
		SourceID:     "b2",
		Organization: &search.Organization{Name: "SME BANK"},
		SwiftBICs:    []string{"RUDVRUMM"},
	})

	idx := NewLists(nil)
	idx.Update(download.Stats{
		Entities: []search.Entity[search.Value]{vessel, otherVessel, aircraft, contact, otherPerson, bank, otherBank},
		Lists:    map[string]int{string(search.SourceUSOFAC): 7},
	})
	ctx := context.Background()

	t.Run("IMO-only query does not scan other vessels", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityVessel,
			Source: search.SourceUSOFAC,
			Vessel: &search.Vessel{IMONumber: "9263643"},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "v1", cands.At(0).SourceID)
	})

	t.Run("MMSI-only query does not scan other vessels", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityVessel,
			Source: search.SourceUSOFAC,
			Vessel: &search.Vessel{MMSI: "518998343"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "v1", cands.At(0).SourceID)
	})

	t.Run("aircraft serial query does not scan other types", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:     search.EntityAircraft,
			Source:   search.SourceUSOFAC,
			Aircraft: &search.Aircraft{SerialNumber: "MSN-12345"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "a1", cands.At(0).SourceID)
	})

	t.Run("email-only query does not scan other persons", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				EmailAddresses: []string{"info@example.com"},
			},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("phone-only query does not scan other persons", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				PhoneNumbers: []string{"+1-202-555-0100"},
			},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("IMO prefix query matches the vessel", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityVessel,
			Source: search.SourceUSOFAC,
			Vessel: &search.Vessel{IMONumber: "9263"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "v1", cands.At(0).SourceID)
	})

	t.Run("IMO QWERTY-adjacent typo matches the vessel", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityVessel,
			Source: search.SourceUSOFAC,
			Vessel: &search.Vessel{IMONumber: "9263642"}, // 3 → 2 on the number row
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "v1", cands.At(0).SourceID)
	})

	t.Run("email prefix query matches the person", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				EmailAddresses: []string{"info@"},
			},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("website-only query does not scan other persons", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				Websites: []string{"https://www.example.com/about"},
			},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("website host query matches listed www host", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				Websites: []string{"example.com"},
			},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("domain subdomain query matches listed eTLD+1", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				Domains: []string{"mail.example.com"},
			},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("domain query matches listed email host", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityPerson,
			Source: search.SourceUSOFAC,
			Contact: search.ContactInfo{
				Domains: []string{"example.com"},
			},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "p1", cands.At(0).SourceID)
	})

	t.Run("SWIFT-only query does not scan other businesses", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:      search.EntityBusiness,
			Source:    search.SourceUSOFAC,
			SwiftBICs: []string{"HNRBBY2X"},
		})
		require.Empty(t, query.PreparedFields.NameFields)
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "b1", cands.At(0).SourceID)
	})

	t.Run("BIC alias 11-character XXX matches listed BIC8", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:      search.EntityBusiness,
			Source:    search.SourceUSOFAC,
			SwiftBICs: []string{"HNRBBY2XXXX"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "b1", cands.At(0).SourceID)
	})

	t.Run("SWIFT query without type finds the bank", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Source:    search.SourceUSOFAC,
			SwiftBICs: []string{"RUDVRUMM"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "b2", cands.At(0).SourceID)
	})

	t.Run("SWIFT prefix query matches the bank", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:      search.EntityBusiness,
			Source:    search.SourceUSOFAC,
			SwiftBICs: []string{"HNRB"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 1, cands.Len())
		require.Equal(t, "b1", cands.At(0).SourceID)
	})

	t.Run("short IMO prefix falls back to the vessel partition", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityVessel,
			Source: search.SourceUSOFAC,
			Vessel: &search.Vessel{IMONumber: "92"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 2, cands.Len())
	})

	t.Run("unknown IMO falls back to the vessel partition", func(t *testing.T) {
		query := mustNorm(search.Entity[search.Value]{
			Type:   search.EntityVessel,
			Source: search.SourceUSOFAC,
			Vessel: &search.Vessel{IMONumber: "0000000"},
		})
		cands, err := idx.SelectCandidates(ctx, query)
		require.NoError(t, err)
		require.Equal(t, 2, cands.Len(), "no blocking-key hits must not drop recall")
	})
}

func TestCorpus_PublicMailNotIndexedAsDomain(t *testing.T) {
	gmailOnly := mustNorm(search.Entity[search.Value]{
		Name:     "Gmail Person",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "g1",
		Person:   &search.Person{Name: "Gmail Person"},
		Contact: search.ContactInfo{
			EmailAddresses: []string{"user@gmail.com"},
		},
	})
	org := mustNorm(search.Entity[search.Value]{
		Name:     "Org Person",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "o1",
		Person:   &search.Person{Name: "Org Person"},
		Contact: search.ContactInfo{
			EmailAddresses: []string{"info@gicdf.org"},
		},
	})
	require.Empty(t, gmailOnly.PreparedFields.Domains)
	require.Equal(t, []string{"gicdf.org"}, org.PreparedFields.Domains)

	idx := NewLists(nil)
	idx.Update(download.Stats{
		Entities: []search.Entity[search.Value]{gmailOnly, org},
		Lists:    map[string]int{string(search.SourceUSOFAC): 2},
	})
	ctx := context.Background()

	query := mustNorm(search.Entity[search.Value]{
		Type:   search.EntityPerson,
		Source: search.SourceUSOFAC,
		Contact: search.ContactInfo{
			Domains: []string{"gmail.com"},
		},
	})
	cands, err := idx.SelectCandidates(ctx, query)
	require.NoError(t, err)
	require.Equal(t, 2, cands.Len(), "gmail.com is not indexed from consumer mail, so domain-only falls back to the partition")
}

func TestCorpus_AltNameCandidates(t *testing.T) {
	person := func(id, name string, alts ...string) search.Entity[search.Value] {
		return mustNorm(search.Entity[search.Value]{
			Name:     name,
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: id,
			Person:   &search.Person{Name: name, AltNames: alts},
		})
	}
	entities := []search.Entity[search.Value]{
		person("1", "John Smith", "Karim Zadran"),
		person("2", "Karim Haddad"),
		person("3", "Maria Lopez"),
		person("4", "Peter Novak"),
		person("5", "Anna Berg"),
		person("6", "Lars Olsen"),
	}

	idx := NewLists(nil)
	idx.Update(download.Stats{
		Entities: entities,
		Lists:    map[string]int{string(search.SourceUSOFAC): len(entities)},
	})

	query := mustNorm(search.Entity[search.Value]{
		Name:   "Karim Zadran",
		Type:   search.EntityPerson,
		Source: search.SourceUSOFAC,
	})
	cands, err := idx.SelectCandidates(context.Background(), query)
	require.NoError(t, err)

	var ids []string
	for i := 0; i < cands.Len(); i++ {
		ids = append(ids, cands.At(i).SourceID)
	}
	require.Contains(t, ids, "1", "a search for a listed alias must select the entity")
}

func TestCorpus_IdentifierHitsRespectSource(t *testing.T) {
	ofacBiz := mustNorm(search.Entity[search.Value]{
		Name:     "Acme Shipping",
		Type:     search.EntityBusiness,
		Source:   search.SourceUSOFAC,
		SourceID: "o1",
		Business: &search.Business{Name: "Acme Shipping"},
		Contact:  search.ContactInfo{EmailAddresses: []string{"info@acme-shipping.example"}},
	})
	euBiz := mustNorm(search.Entity[search.Value]{
		Name:     "Acme Shipping Europe",
		Type:     search.EntityBusiness,
		Source:   search.SourceEUCSL,
		SourceID: "e1",
		Business: &search.Business{Name: "Acme Shipping Europe"},
		Contact:  search.ContactInfo{EmailAddresses: []string{"info@acme-shipping.example"}},
	})

	idx := NewLists(nil)
	idx.Update(download.Stats{
		Entities: []search.Entity[search.Value]{ofacBiz, euBiz},
		Lists: map[string]int{
			string(search.SourceUSOFAC): 1,
			string(search.SourceEUCSL):  1,
		},
	})

	query := mustNorm(search.Entity[search.Value]{
		Type:    search.EntityBusiness,
		Source:  search.SourceUSOFAC,
		Contact: search.ContactInfo{EmailAddresses: []string{"info@acme-shipping.example"}},
	})
	cands, err := idx.SelectCandidates(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 1, cands.Len())
	require.Equal(t, "o1", cands.At(0).SourceID)
}

func mustNorm(e search.Entity[search.Value]) search.Entity[search.Value] {
	return e.Normalize()
}

func BenchmarkSelectCandidates(b *testing.B) {
	entities := make([]search.Entity[search.Value], 0, 4400)
	for i := 0; i < 4000; i++ {
		entities = append(entities, mustNorm(search.Entity[search.Value]{
			Name:     "Acme Company Limited",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: fmt.Sprintf("c%d", i),
			Business: &search.Business{Name: "Acme Company Limited"},
		}))
	}
	for i := 0; i < 200; i++ {
		entities = append(entities, mustNorm(search.Entity[search.Value]{
			Name:     "Ocean Shipping Limited",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: fmt.Sprintf("s%d", i),
			Business: &search.Business{Name: "Ocean Shipping Limited"},
		}))
	}
	for i := 0; i < 200; i++ {
		entities = append(entities, mustNorm(search.Entity[search.Value]{
			Name:     "Ocean Freight Group",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: fmt.Sprintf("f%d", i),
			Business: &search.Business{Name: "Ocean Freight Group"},
		}))
	}

	idx := NewLists(nil)
	idx.Update(download.Stats{
		Entities: entities,
		Lists:    map[string]int{string(search.SourceUSOFAC): len(entities)},
	})
	query := mustNorm(search.Entity[search.Value]{
		Name:   "Ocean Shipping Limited",
		Type:   search.EntityBusiness,
		Source: search.SourceUSOFAC,
	})
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cands, err := idx.SelectCandidates(ctx, query)
		if err != nil {
			b.Fatal(err)
		}
		if cands.Len() == 0 {
			b.Fatal("expected candidates")
		}
	}
}

func TestCryptoKey(t *testing.T) {
	// EIP-55 mixed-case and lowercase must produce identical index keys
	require.Equal(t,
		cryptoKey("ETH", "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"),
		cryptoKey("eth", "0x098b716b8aaf21512996dc57eb0615e2383e2f96"),
	)

	// BTC and XBT with Bech32 case differences must produce identical index keys
	require.Equal(t,
		cryptoKey("XBT", "bc1qvhnfknw852ephxyc5hm4q520zmvf9maphetc9z"),
		cryptoKey("BTC", "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"),
	)

	// Base58 addresses must remain case-sensitive in the index
	require.NotEqual(t,
		cryptoKey("TRX", "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"),
		cryptoKey("TRX", "tnpeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"),
	)
}

func TestSelectCandidates_CryptoAddressWithoutCurrency(t *testing.T) {
	entities := []search.Entity[search.Value]{
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"},
			},
		},
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "2",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "XBT", Address: "bc1qvhnfknw852ephxyc5hm4q520zmvf9maphetc9z"},
			},
		},
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "decoy",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "TRX", Address: "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"},
			},
		},
	}

	c := buildCorpus(entities, nil)

	// Query has one normalized address with currency and a second address without currency.
	// Both matching entities must remain in the candidate set on the fast path.
	query := search.Entity[search.Value]{
		Source: search.SourceUSOFAC,
		Type:   search.EntityPerson,
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "eth", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"},
			{Currency: "", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
		},
	}

	got := c.selectCandidates(query, CandidateOpts{})
	require.Equal(t, 2, got.Len())

	sourceIDs := make([]string, 0, got.Len())
	for i := 0; i < got.Len(); i++ {
		sourceIDs = append(sourceIDs, got.At(i).SourceID)
	}
	require.ElementsMatch(t, []string{"1", "2"}, sourceIDs)
}

func TestSelectCandidates_CryptoAddressWithoutCurrencySOL(t *testing.T) {
	entities := []search.Entity[search.Value]{
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "sol-1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "SOL", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
			},
		},
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "decoy",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"},
			},
		},
	}

	c := buildCorpus(entities, nil)

	query := search.Entity[search.Value]{
		Source: search.SourceUSOFAC,
		Type:   search.EntityPerson,
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
		},
	}

	got := c.selectCandidates(query, CandidateOpts{})
	require.Equal(t, 1, got.Len())
	require.Equal(t, "sol-1", got.At(0).SourceID)
}

func TestSelectCandidates_SOLAgainstNoCurrencyUppercaseBC1(t *testing.T) {
	entities := []search.Entity[search.Value]{
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "empty-bc1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
			},
		},
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "eth-1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"},
			},
		},
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "decoy",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "TRX", Address: "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"},
			},
		},
	}

	c := buildCorpus(entities, nil)

	// A second identifier hit must not hide the empty-currency record.
	query := search.Entity[search.Value]{
		Source: search.SourceUSOFAC,
		Type:   search.EntityPerson,
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "SOL", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
			{Currency: "eth", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"},
		},
	}

	got := c.selectCandidates(query, CandidateOpts{})
	require.Equal(t, 2, got.Len())

	sourceIDs := make([]string, 0, got.Len())
	for i := 0; i < got.Len(); i++ {
		sourceIDs = append(sourceIDs, got.At(i).SourceID)
	}
	require.ElementsMatch(t, []string{"empty-bc1", "eth-1"}, sourceIDs)
}

func TestSelectCandidates_SourceIDWithCryptoAddress(t *testing.T) {
	entities := []search.Entity[search.Value]{
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "target-id",
		},
		{
			Source:   search.SourceUSOFAC,
			Type:     search.EntityPerson,
			SourceID: "crypto-hit",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"},
			},
		},
	}

	c := buildCorpus(entities, nil)

	query := search.Entity[search.Value]{
		Source:   search.SourceUSOFAC,
		Type:     search.EntityPerson,
		SourceID: "target-id",
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "eth", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"},
		},
	}

	got := c.selectCandidates(query, CandidateOpts{})
	require.Equal(t, 2, got.Len())

	sourceIDs := make([]string, 0, got.Len())
	for i := 0; i < got.Len(); i++ {
		sourceIDs = append(sourceIDs, got.At(i).SourceID)
	}
	require.ElementsMatch(t, []string{"target-id", "crypto-hit"}, sourceIDs)
}

func TestCorpus_EVMCrossChainCryptoHits(t *testing.T) {
	entities := []search.Entity[search.Value]{
		search.Entity[search.Value]{
			Name:     "Sanctioned EVM Wallet",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "evm-1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"},
			},
		}.Normalize(),
	}

	c := buildCorpus(entities, nil)

	query := search.Entity[search.Value]{
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "USDT", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"},
		},
	}.Normalize()

	hits := c.cryptoHits(query, []int{0})
	require.Contains(t, hits, 0)
}

func TestCorpus_EVMIncompatibleCurrencyDoesNotSuppressNameMatch(t *testing.T) {
	sharedAddr := "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"
	entities := []search.Entity[search.Value]{
		search.Entity[search.Value]{
			Name:     "Unrelated Non-EVM Record",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "non-evm-1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "BTC", Address: sharedAddr},
			},
		}.Normalize(),
		search.Entity[search.Value]{
			Name:     "Target Trading LLC",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "name-match-1",
		}.Normalize(),
	}

	c := buildCorpus(entities, nil)

	query := search.Entity[search.Value]{
		Name: "Target Trading LLC",
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "USDT", Address: sharedAddr},
		},
	}.Normalize()

	// Incompatible currency must not produce a crypto hit.
	require.Empty(t, c.cryptoHits(query, []int{0, 1}))

	// Candidate selection must still surface the valid name match.
	got := c.selectCandidates(query, CandidateOpts{})
	sourceIDs := make([]string, 0, got.Len())
	for i := 0; i < got.Len(); i++ {
		sourceIDs = append(sourceIDs, got.At(i).SourceID)
	}
	require.Contains(t, sourceIDs, "name-match-1")
}

func TestCorpus_TRONCrossTokenCryptoHits(t *testing.T) {
	entities := []search.Entity[search.Value]{
		search.Entity[search.Value]{
			Name:     "Sanctioned TRON Wallet",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "tron-1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "TRX", Address: "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"},
			},
		}.Normalize(),
	}

	c := buildCorpus(entities, nil)

	queryBase58 := search.Entity[search.Value]{
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "USDT", Address: "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"},
		},
	}.Normalize()
	require.Contains(t, c.cryptoHits(queryBase58, []int{0}), 0)

	queryHex := search.Entity[search.Value]{
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "USDT", Address: "418840E6C55B9ADA326D211D818C34A994AECED808"},
		},
	}.Normalize()
	require.Contains(t, c.cryptoHits(queryHex, []int{0}), 0)
}

func TestCorpus_TRONIncompatibleCurrencyDoesNotSuppressNameMatch(t *testing.T) {
	sharedAddr := "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"
	entities := []search.Entity[search.Value]{
		search.Entity[search.Value]{
			Name:     "Unrelated Non-TRON Record",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "non-tron-1",
			CryptoAddresses: []search.CryptoAddress{
				{Currency: "BTC", Address: sharedAddr},
			},
		}.Normalize(),
		search.Entity[search.Value]{
			Name:     "Target Trading LLC",
			Type:     search.EntityBusiness,
			Source:   search.SourceUSOFAC,
			SourceID: "name-match-1",
		}.Normalize(),
	}

	c := buildCorpus(entities, nil)

	query := search.Entity[search.Value]{
		Name: "Target Trading LLC",
		CryptoAddresses: []search.CryptoAddress{
			{Currency: "USDT", Address: sharedAddr},
		},
	}.Normalize()

	// Incompatible currency must not produce a crypto hit.
	require.Empty(t, c.cryptoHits(query, []int{0, 1}))

	// Candidate selection must still surface the valid name match.
	got := c.selectCandidates(query, CandidateOpts{})
	sourceIDs := make([]string, 0, got.Len())
	for i := 0; i < got.Len(); i++ {
		sourceIDs = append(sourceIDs, got.At(i).SourceID)
	}
	require.Contains(t, sourceIDs, "name-match-1")
}
