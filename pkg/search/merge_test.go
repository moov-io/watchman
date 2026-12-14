package search_test

import (
	"testing"
	"time"

	"github.com/moov-io/watchman/internal/cslustest"
	"github.com/moov-io/watchman/internal/entitytest"
	"github.com/moov-io/watchman/internal/ofactest"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

var (
	johnDoe = search.Entity[search.Value]{
		Name:     "John Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "12345",

		Person: &search.Person{
			Name:   "John Doe",
			Gender: search.GenderMale,
		},

		Contact: search.ContactInfo{
			EmailAddresses: []string{"john.doe@example.com"},
			PhoneNumbers:   []string{"123.456.7890"},
		},

		Addresses: []search.Address{
			{
				Line1:      "123 First St",
				City:       "Anytown",
				State:      "CA",
				PostalCode: "90210",
				Country:    "US",
			},
		},

		CryptoAddresses: []search.CryptoAddress{
			{
				Currency: "BTC",
				Address:  "be503b97-a5ec-4494-aacd-dc97c70293f3",
			},
		},
	}

	johnnyBirthDate = time.Date(1971, time.March, 26, 0, 0, 0, 0, time.UTC)
	johnnyDoe       = search.Entity[search.Value]{
		Name:     "Johnny Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "12345",

		Person: &search.Person{
			Name:      "Johnny Doe",
			BirthDate: &johnnyBirthDate,
			GovernmentIDs: []search.GovernmentID{
				{
					Type:       search.GovernmentIDPassport,
					Country:    "US",
					Identifier: "1981204918019",
				},
			},
		},

		Contact: search.ContactInfo{
			PhoneNumbers:   []string{"123.456.7890"},
			EmailAddresses: []string{"johnny.doe@example.com"},
			Websites:       []string{"http://johnnydoe.com"},
		},

		Addresses: []search.Address{
			{
				Line1:      "123 First St",
				Line2:      "Unit 456",
				City:       "Anytown",
				State:      "CA",
				PostalCode: "90210",
				Country:    "US",
			},
		},
	}

	johnJohnnyMerged = search.Entity[search.Value]{
		Name:     "John Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "12345",

		Person: &search.Person{
			Name:      "John Doe",
			AltNames:  []string{"Johnny Doe"},
			Gender:    "male",
			BirthDate: &johnnyBirthDate,
			GovernmentIDs: []search.GovernmentID{
				{Type: "passport", Country: "US", Identifier: "1981204918019"},
			},
		},

		Contact: search.ContactInfo{
			EmailAddresses: []string{"john.doe@example.com", "johnny.doe@example.com"},
			PhoneNumbers:   []string{"123.456.7890"},
			Websites:       []string{"http://johnnydoe.com"},
		},

		Addresses: []search.Address{
			{
				Line1:      "123 First St",
				City:       "Anytown",
				PostalCode: "90210",
				State:      "CA",
				Country:    "US",
			},
			{
				Line1:      "123 First St",
				Line2:      "Unit 456",
				City:       "Anytown",
				PostalCode: "90210",
				State:      "CA",
				Country:    "US",
			},
		},

		CryptoAddresses: []search.CryptoAddress{
			{
				Currency: "BTC",
				Address:  "be503b97-a5ec-4494-aacd-dc97c70293f3",
			},
		},
	}
)

func TestMerge(t *testing.T) {
	input := []search.Entity[search.Value]{johnDoe, johnnyDoe}
	merged := search.Merge(input)
	require.Len(t, merged, 1)

	require.Equal(t, johnJohnnyMerged.Name, merged[0].Name)
	require.Equal(t, johnJohnnyMerged.Type, merged[0].Type)
	require.Equal(t, johnJohnnyMerged.Source, merged[0].Source)

	require.Equal(t, johnJohnnyMerged.SourceID, merged[0].SourceID)

	require.Equal(t, johnJohnnyMerged.Person, merged[0].Person)
	require.Equal(t, johnJohnnyMerged.Business, merged[0].Business)
	require.Equal(t, johnJohnnyMerged.Organization, merged[0].Organization)
	require.Equal(t, johnJohnnyMerged.Aircraft, merged[0].Aircraft)
	require.Equal(t, johnJohnnyMerged.Vessel, merged[0].Vessel)

	require.Equal(t, johnJohnnyMerged.Contact, merged[0].Contact)
	require.ElementsMatch(t, johnJohnnyMerged.Addresses, merged[0].Addresses)
	require.ElementsMatch(t, johnJohnnyMerged.CryptoAddresses, merged[0].CryptoAddresses)

	require.ElementsMatch(t, johnJohnnyMerged.Affiliations, merged[0].Affiliations)
	require.Equal(t, johnJohnnyMerged.SanctionsInfo, merged[0].SanctionsInfo)
	require.ElementsMatch(t, johnJohnnyMerged.HistoricalInfo, merged[0].HistoricalInfo)
}

func TestMerge__Identity(t *testing.T) {
	// mostly to check that the code doens't panic or empty out fields

	t.Run("person", func(t *testing.T) {
		entity := ofactest.FindEntity(t, "10278")
		require.NotNil(t, entity.Person)

		got := search.Merge([]search.Entity[search.Value]{entity})
		require.Len(t, got, 1)

		entitytest.Equal(t, entity, got[0])
	})

	t.Run("business", func(t *testing.T) {
		entity := ofactest.FindEntity(t, "12685")
		require.NotNil(t, entity.Business)

		got := search.Merge([]search.Entity[search.Value]{entity})
		require.Len(t, got, 1)

		entitytest.Equal(t, entity, got[0])
	})

	t.Run("organization", func(t *testing.T) {
		entity := cslustest.FindEntity(t, "18283")
		require.NotNil(t, entity.Organization)

		got := search.Merge([]search.Entity[search.Value]{entity})
		require.Len(t, got, 1)

		entitytest.Equal(t, entity, got[0])
	})

	t.Run("aircraft", func(t *testing.T) {
		entity := ofactest.FindEntity(t, "20540")
		require.NotNil(t, entity.Aircraft)

		got := search.Merge([]search.Entity[search.Value]{entity})
		require.Len(t, got, 1)

		entitytest.Equal(t, entity, got[0])
	})

	t.Run("vessel", func(t *testing.T) {
		entity := ofactest.FindEntity(t, "40716")
		require.NotNil(t, entity.Vessel)

		got := search.Merge([]search.Entity[search.Value]{entity})
		require.Len(t, got, 1)

		entitytest.Equal(t, entity, got[0])
	})
}

func TestMerge__GovernmentIDsFromDifferentCountries(t *testing.T) {
	first := search.Entity[search.Value]{
		Name:     "John Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "12345",
		Person: &search.Person{
			Name: "John Doe",
			GovernmentIDs: []search.GovernmentID{
				{Type: search.GovernmentIDPassport, Country: "US", Identifier: "A1234567"},
			},
		},
	}
	second := search.Entity[search.Value]{
		Name:     "John Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceUSOFAC,
		SourceID: "12345",
		Person: &search.Person{
			Name: "John Doe",
			GovernmentIDs: []search.GovernmentID{
				{Type: search.GovernmentIDPassport, Country: "CA", Identifier: "A1234567"},
			},
		},
	}

	merged := search.Merge([]search.Entity[search.Value]{first, second})
	require.Len(t, merged, 1)
	require.NotNil(t, merged[0].Person)

	// same passport number, issued by two countries: both are kept
	require.Len(t, merged[0].Person.GovernmentIDs, 2)
}

func TestMerge__PreservesTypedSubstructsWhenOtherNil(t *testing.T) {
	cases := []struct {
		name        string
		withDetails search.Entity[search.Value]
		partial     search.Entity[search.Value]
		check       func(t *testing.T, got search.Entity[search.Value])
	}{
		{
			name: "person",
			withDetails: search.Entity[search.Value]{
				Name:     "John Doe",
				Type:     search.EntityPerson,
				Source:   search.SourceUSOFAC,
				SourceID: "p-1",
				Person: &search.Person{
					Name:   "John Doe",
					Gender: search.GenderMale,
					GovernmentIDs: []search.GovernmentID{
						{Type: search.GovernmentIDPassport, Country: "US", Identifier: "A1234567"},
					},
				},
			},
			partial: search.Entity[search.Value]{
				Name:      "John Doe",
				Type:      search.EntityPerson,
				Source:    search.SourceUSOFAC,
				SourceID:  "p-1",
				Addresses: []search.Address{{Line1: "123 Main St", Country: "US"}},
			},
			check: func(t *testing.T, got search.Entity[search.Value]) {
				require.NotNil(t, got.Person)
				require.Equal(t, search.GenderMale, got.Person.Gender)
				require.Len(t, got.Person.GovernmentIDs, 1)
				require.Len(t, got.Addresses, 1)
			},
		},
		{
			name: "business",
			withDetails: search.Entity[search.Value]{
				Name:     "Acme Corp",
				Type:     search.EntityBusiness,
				Source:   search.SourceUSOFAC,
				SourceID: "b-1",
				Business: &search.Business{
					Name: "Acme Corp",
					GovernmentIDs: []search.GovernmentID{
						{Type: search.GovernmentIDTax, Country: "US", Identifier: "12-3456789"},
					},
				},
			},
			partial: search.Entity[search.Value]{
				Name:      "Acme Corp",
				Type:      search.EntityBusiness,
				Source:    search.SourceUSOFAC,
				SourceID:  "b-1",
				Addresses: []search.Address{{Line1: "100 Market St", Country: "US"}},
			},
			check: func(t *testing.T, got search.Entity[search.Value]) {
				require.NotNil(t, got.Business)
				require.Len(t, got.Business.GovernmentIDs, 1)
				require.Len(t, got.Addresses, 1)
			},
		},
		{
			name: "organization",
			withDetails: search.Entity[search.Value]{
				Name:     "Org One",
				Type:     search.EntityOrganization,
				Source:   search.SourceUSOFAC,
				SourceID: "o-1",
				Organization: &search.Organization{
					Name: "Org One",
					GovernmentIDs: []search.GovernmentID{
						{Type: search.GovernmentIDBusinessRegisration, Country: "GB", Identifier: "REG-99"},
					},
				},
			},
			partial: search.Entity[search.Value]{
				Name:      "Org One",
				Type:      search.EntityOrganization,
				Source:    search.SourceUSOFAC,
				SourceID:  "o-1",
				Addresses: []search.Address{{Line1: "10 Downing St", Country: "GB"}},
			},
			check: func(t *testing.T, got search.Entity[search.Value]) {
				require.NotNil(t, got.Organization)
				require.Len(t, got.Organization.GovernmentIDs, 1)
				require.Len(t, got.Addresses, 1)
			},
		},
		{
			name: "aircraft",
			withDetails: search.Entity[search.Value]{
				Name:     "Tail 123",
				Type:     search.EntityAircraft,
				Source:   search.SourceUSOFAC,
				SourceID: "a-1",
				Aircraft: &search.Aircraft{
					Name:         "Tail 123",
					ICAOCode:     "A1B2C3",
					SerialNumber: "SN-42",
				},
			},
			partial: search.Entity[search.Value]{
				Name:     "Tail 123",
				Type:     search.EntityAircraft,
				Source:   search.SourceUSOFAC,
				SourceID: "a-1",
				Contact:  search.ContactInfo{Websites: []string{"https://example.com"}},
			},
			check: func(t *testing.T, got search.Entity[search.Value]) {
				require.NotNil(t, got.Aircraft)
				require.Equal(t, "A1B2C3", got.Aircraft.ICAOCode)
				require.Equal(t, "SN-42", got.Aircraft.SerialNumber)
				require.Len(t, got.Contact.Websites, 1)
			},
		},
		{
			name: "vessel",
			withDetails: search.Entity[search.Value]{
				Name:     "MV Horizon",
				Type:     search.EntityVessel,
				Source:   search.SourceUSOFAC,
				SourceID: "v-1",
				Vessel: &search.Vessel{
					Name:      "MV Horizon",
					IMONumber: "9000001",
					Flag:      "PA",
				},
			},
			partial: search.Entity[search.Value]{
				Name:     "MV Horizon",
				Type:     search.EntityVessel,
				Source:   search.SourceUSOFAC,
				SourceID: "v-1",
				Contact:  search.ContactInfo{PhoneNumbers: []string{"+15551234567"}},
			},
			check: func(t *testing.T, got search.Entity[search.Value]) {
				require.NotNil(t, got.Vessel)
				require.Equal(t, "9000001", got.Vessel.IMONumber)
				require.Equal(t, "PA", got.Vessel.Flag)
				require.Len(t, got.Contact.PhoneNumbers, 1)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, pair := range [][]search.Entity[search.Value]{
				{tc.withDetails, tc.partial},
				{tc.partial, tc.withDetails},
			} {
				merged := search.Merge(pair)
				require.Len(t, merged, 1)
				tc.check(t, merged[0])
			}
		})
	}
}

func TestMerge__NormalizeDropsOffTypeSubstructs(t *testing.T) {
	personWithAlias := search.Entity[search.Value]{
		Name:     "Jane Doe",
		Type:     search.EntityPerson,
		Source:   search.SourceList("csv_ingest"),
		SourceID: "mixed-1",
		Person: &search.Person{
			Name:     "Jane Doe",
			AltNames: []string{"Jane Alias"},
		},
		Business: &search.Business{
			Name: "Jane Doe",
		},
	}

	merged := search.Merge([]search.Entity[search.Value]{personWithAlias})
	require.Len(t, merged, 1)
	require.NotNil(t, merged[0].Person)
	require.Nil(t, merged[0].Business)
	require.Equal(t, []string{"jane alias"}, merged[0].PreparedFields.AltNames)
	require.Equal(t, [][]string{{"jane", "alias"}}, merged[0].PreparedFields.AltNameFields)
}
