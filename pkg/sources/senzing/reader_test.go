package senzing

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moov-io/watchman/pkg/search"
	"github.com/stretchr/testify/require"
)

func TestReadEntities_JSONLines(t *testing.T) {
	input := `{"DATA_SOURCE":"TEST","RECORD_ID":"1001","RECORD_TYPE":"PERSON","NAME_FIRST":"John","NAME_LAST":"Smith"}
{"DATA_SOURCE":"TEST","RECORD_ID":"1002","RECORD_TYPE":"ORGANIZATION","NAME_ORG":"Acme Corp"}`

	entities, err := ReadEntities(strings.NewReader(input), "test-source")
	require.NoError(t, err)
	require.Len(t, entities, 2)

	// Verify person
	require.Equal(t, search.EntityPerson, entities[0].Type)
	require.Equal(t, "John Smith", entities[0].Name)
	require.Equal(t, "1001", entities[0].SourceID)
	require.Equal(t, search.SourceList("test-source"), entities[0].Source)

	// Verify organization
	require.Equal(t, search.EntityBusiness, entities[1].Type)
	require.Equal(t, "Acme Corp", entities[1].Name)
	require.Equal(t, "1002", entities[1].SourceID)
}

func TestReadEntities_JSONArray(t *testing.T) {
	input := `[
		{"DATA_SOURCE":"TEST","RECORD_ID":"1001","RECORD_TYPE":"PERSON","NAME_FIRST":"Jane","NAME_LAST":"Doe"},
		{"DATA_SOURCE":"TEST","RECORD_ID":"1002","RECORD_TYPE":"ORGANIZATION","NAME_ORG":"Widget Inc"}
	]`

	entities, err := ReadEntities(strings.NewReader(input), "test-source")
	require.NoError(t, err)
	require.Len(t, entities, 2)

	require.Equal(t, search.EntityPerson, entities[0].Type)
	require.Equal(t, "Jane Doe", entities[0].Name)

	require.Equal(t, search.EntityBusiness, entities[1].Type)
	require.Equal(t, "Widget Inc", entities[1].Name)
}

func TestReadEntities_WithFeatures(t *testing.T) {
	input := `{"DATA_SOURCE":"CUSTOMERS","RECORD_ID":"1001","FEATURES":[{"RECORD_TYPE":"PERSON"},{"NAME_FIRST":"Robert","NAME_LAST":"Smith"},{"ADDR_LINE1":"123 Main St","ADDR_CITY":"Las Vegas","ADDR_STATE":"NV"}]}`

	entities, err := ReadEntities(strings.NewReader(input), "customers")
	require.NoError(t, err)
	require.Len(t, entities, 1)

	require.Equal(t, search.EntityPerson, entities[0].Type)
	require.Equal(t, "Robert Smith", entities[0].Name)
	require.Len(t, entities[0].Addresses, 1)
	require.Equal(t, "123 Main St", entities[0].Addresses[0].Line1)
	require.Equal(t, "Las Vegas", entities[0].Addresses[0].City)
	require.Equal(t, "NV", entities[0].Addresses[0].State)
}

func TestReadEntities_NameTypes(t *testing.T) {
	fd, err := os.Open(filepath.Join("testdata", "names_array.jsonl"))
	require.NoError(t, err)
	t.Cleanup(func() { fd.Close() })

	entities, err := ReadEntities(fd, "test")
	require.NoError(t, err)
	require.Len(t, entities, 4)

	// NAMES array with NAME_ORG, the shape OpenSanctions exports for organizations
	require.Equal(t, search.EntityBusiness, entities[0].Type)
	require.Equal(t, "Shenzhen DJI Innovation Technology Co., Ltd.", entities[0].Name)
	require.Equal(t, []string{"Shenzhen DJI Technology Co., Ltd.", "DJI"}, entities[0].Business.AltNames)

	// FEATURES: the ALIAS name must not overwrite the PRIMARY name
	require.Equal(t, search.EntityBusiness, entities[1].Type)
	require.Equal(t, "Xinjiang Production and Construction Corps", entities[1].Name)
	require.Equal(t, []string{"XPCC"}, entities[1].Business.AltNames)

	// FEATURES with only an ALIAS name: it stands in as the name
	require.Equal(t, "Hytera Communications Corporation", entities[2].Name)
	require.Empty(t, entities[2].Business.AltNames)

	// Person with the PRIMARY name listed second
	require.Equal(t, search.EntityPerson, entities[3].Type)
	require.Equal(t, "Robert Smith", entities[3].Name)
	require.Equal(t, []string{"Bob Smith"}, entities[3].Person.AltNames)
}

func TestReadEntities_GovernmentIDs(t *testing.T) {
	input := `{"DATA_SOURCE":"TEST","RECORD_ID":"1001","RECORD_TYPE":"PERSON","NAME_FIRST":"John","NAME_LAST":"Doe","SSN":"123-45-6789","PASSPORT_NUMBER":"AB123456","PASSPORT_COUNTRY":"US","TAX_ID_NUMBER":"98-7654321","DRIVERS_LICENSE_NUMBER":"D1234567","DRIVERS_LICENSE_STATE":"CA"}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)
	require.NotNil(t, entities[0].Person)
	require.Len(t, entities[0].Person.GovernmentIDs, 4)

	// Check SSN
	var foundSSN, foundPassport, foundTax, foundDL bool
	for _, id := range entities[0].Person.GovernmentIDs {
		switch id.Type {
		case search.GovernmentIDSSN:
			require.Equal(t, "123-45-6789", id.Identifier)
			foundSSN = true
		case search.GovernmentIDPassport:
			require.Equal(t, "AB123456", id.Identifier)
			require.Equal(t, "US", id.Country)
			foundPassport = true
		case search.GovernmentIDTax:
			require.Equal(t, "98-7654321", id.Identifier)
			foundTax = true
		case search.GovernmentIDDriversLicense:
			require.Equal(t, "D1234567", id.Identifier)
			require.Equal(t, "CA", id.Country)
			foundDL = true
		}
	}
	require.True(t, foundSSN, "SSN not found")
	require.True(t, foundPassport, "Passport not found")
	require.True(t, foundTax, "Tax ID not found")
	require.True(t, foundDL, "Drivers License not found")
}

func TestReadEntities_ContactInfo(t *testing.T) {
	input := `{"DATA_SOURCE":"TEST","RECORD_ID":"1001","RECORD_TYPE":"PERSON","NAME_FIRST":"John","NAME_LAST":"Doe","PHONE_NUMBER":"555-123-4567","EMAIL_ADDRESS":"john@example.com","WEBSITE_ADDRESS":"https://example.com"}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)

	require.Equal(t, []string{"555-123-4567"}, entities[0].Contact.PhoneNumbers)
	require.Equal(t, []string{"john@example.com"}, entities[0].Contact.EmailAddresses)
	require.Equal(t, []string{"https://example.com"}, entities[0].Contact.Websites)
}

func TestReadEntities_Dates(t *testing.T) {
	input := `{"DATA_SOURCE":"TEST","RECORD_ID":"1001","RECORD_TYPE":"PERSON","NAME_FIRST":"John","NAME_LAST":"Doe","DATE_OF_BIRTH":"1985-03-15","DATE_OF_DEATH":"2020-12-25"}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)
	require.NotNil(t, entities[0].Person)
	require.NotNil(t, entities[0].Person.BirthDate)
	require.NotNil(t, entities[0].Person.DeathDate)

	expectedBirth := time.Date(1985, 3, 15, 0, 0, 0, 0, time.UTC)
	expectedDeath := time.Date(2020, 12, 25, 0, 0, 0, 0, time.UTC)
	require.Equal(t, expectedBirth, *entities[0].Person.BirthDate)
	require.Equal(t, expectedDeath, *entities[0].Person.DeathDate)
}

func TestReadEntities_USSlashDates(t *testing.T) {
	input := `{"DATA_SOURCE":"TEST","RECORD_ID":"1001","RECORD_TYPE":"PERSON","NAME_FIRST":"John","NAME_LAST":"Doe","DATE_OF_BIRTH":"03/04/1980"}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)
	require.NotNil(t, entities[0].Person)
	require.NotNil(t, entities[0].Person.BirthDate)

	// MM/DD/YYYY: 4 March 1980
	expected := time.Date(1980, 3, 4, 0, 0, 0, 0, time.UTC)
	require.Equal(t, expected, *entities[0].Person.BirthDate)
}

func TestReadEntities_Gender(t *testing.T) {
	tests := []struct {
		input    string
		expected search.Gender
	}{
		{`{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","GENDER":"M"}`, search.GenderMale},
		{`{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","GENDER":"MALE"}`, search.GenderMale},
		{`{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","GENDER":"F"}`, search.GenderFemale},
		{`{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","GENDER":"FEMALE"}`, search.GenderFemale},
		{`{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","GENDER":""}`, search.GenderUnknown},
		{`{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A"}`, search.GenderUnknown},
	}

	for _, tc := range tests {
		entities, err := ReadEntities(strings.NewReader(tc.input), "test")
		require.NoError(t, err)
		require.Len(t, entities, 1)
		require.NotNil(t, entities[0].Person)
		require.Equal(t, tc.expected, entities[0].Person.Gender)
	}
}

func TestReadEntities_AutoDetectType(t *testing.T) {
	// When RECORD_TYPE is missing, should auto-detect based on fields
	personInput := `{"DATA_SOURCE":"T","RECORD_ID":"1","NAME_FIRST":"John","NAME_LAST":"Doe"}`
	orgInput := `{"DATA_SOURCE":"T","RECORD_ID":"2","NAME_ORG":"Acme Corp"}`

	personEntities, err := ReadEntities(strings.NewReader(personInput), "test")
	require.NoError(t, err)
	require.Len(t, personEntities, 1)
	require.Equal(t, search.EntityPerson, personEntities[0].Type)

	orgEntities, err := ReadEntities(strings.NewReader(orgInput), "test")
	require.NoError(t, err)
	require.Len(t, orgEntities, 1)
	require.Equal(t, search.EntityBusiness, orgEntities[0].Type)
}

func TestReadEntities_EmptyInput(t *testing.T) {
	entities, err := ReadEntities(strings.NewReader(""), "test")
	require.NoError(t, err)
	require.Nil(t, entities)

	entities, err = ReadEntities(strings.NewReader("   \n\n  "), "test")
	require.NoError(t, err)
	require.Nil(t, entities)
}

func TestReadEntities_FromTestFiles(t *testing.T) {
	t.Run("persons.jsonl", func(t *testing.T) {
		f, err := os.Open(filepath.Join("testdata", "persons.jsonl"))
		require.NoError(t, err)
		defer f.Close()

		entities, err := ReadEntities(f, "test-persons")
		require.NoError(t, err)
		require.Len(t, entities, 3)

		// First person
		require.Equal(t, "John Smith", entities[0].Name)
		require.Equal(t, "1001", entities[0].SourceID)

		// Second person with middle name
		require.Equal(t, "Jane Marie Doe", entities[1].Name)

		// Third person with full name
		require.Equal(t, "Robert James Wilson Jr", entities[2].Name)
	})

	t.Run("organizations.json", func(t *testing.T) {
		f, err := os.Open(filepath.Join("testdata", "organizations.json"))
		require.NoError(t, err)
		defer f.Close()

		entities, err := ReadEntities(f, "test-orgs")
		require.NoError(t, err)
		require.Len(t, entities, 2)

		require.Equal(t, "Acme Corporation", entities[0].Name)
		require.Equal(t, search.EntityBusiness, entities[0].Type)

		require.Equal(t, "Global Trading Ltd", entities[1].Name)
	})

	t.Run("features_format.jsonl", func(t *testing.T) {
		f, err := os.Open(filepath.Join("testdata", "features_format.jsonl"))
		require.NoError(t, err)
		defer f.Close()

		entities, err := ReadEntities(f, "features-test")
		require.NoError(t, err)
		require.Len(t, entities, 2)

		// Person with features
		require.Equal(t, search.EntityPerson, entities[0].Type)
		require.Equal(t, "Robert Smith", entities[0].Name)
		require.Len(t, entities[0].Addresses, 1)

		// Organization with features
		require.Equal(t, search.EntityBusiness, entities[1].Type)
		require.Equal(t, "Widget Inc", entities[1].Name)
	})
}

func TestReadEntities_AddressCombine(t *testing.T) {
	input := `{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","ADDR_LINE1":"123 Main","ADDR_LINE2":"Suite 100","ADDR_LINE3":"Floor 5","ADDR_CITY":"NYC","ADDR_STATE":"NY","ADDR_POSTAL_CODE":"10001","ADDR_COUNTRY":"US"}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)
	require.Len(t, entities[0].Addresses, 1)

	addr := entities[0].Addresses[0]
	require.Equal(t, "123 Main", addr.Line1)
	require.Equal(t, "Suite 100, Floor 5", addr.Line2)
	require.Equal(t, "NYC", addr.City)
	require.Equal(t, "NY", addr.State)
	require.Equal(t, "10001", addr.PostalCode)
	require.Equal(t, "US", addr.Country)
}

func TestReadEntities_FullAddress(t *testing.T) {
	input := `{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FIRST":"A","ADDR_FULL":"123 Main St, New York, NY 10001"}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)
	require.Len(t, entities[0].Addresses, 1)
	require.Equal(t, "123 Main St, New York, NY 10001", entities[0].Addresses[0].Line1)
}

func TestReadEntities_RepeatedFeatures(t *testing.T) {
	// OpenSanctions exports every value as its own FEATURES entry
	features := `{"ADDR_FULL":"1 Lenin St, Moscow"},{"ADDR_LINE1":"5 Hamra St","ADDR_CITY":"Damascus","ADDR_COUNTRY":"sy"},` +
		`{"PHONE_NUMBER":"+7 111"},{"PHONE_NUMBER":"+963 222"},` +
		`{"EMAIL_ADDRESS":"a@example.com"},{"EMAIL_ADDRESS":"b@example.com"},` +
		`{"WEBSITE_ADDRESS":"https://a.example.com"},{"WEBSITE_ADDRESS":"https://b.example.com"},` +
		`{"SSN":"111-11-1111"},{"SSN":"222-22-2222"},` +
		`{"PASSPORT_NUMBER":"RU111111","PASSPORT_COUNTRY":"ru"},{"PASSPORT_NUMBER":"SY222222"},` +
		`{"TAX_ID_NUMBER":"770000000001","TAX_ID_COUNTRY":"ru"},{"TAX_ID_NUMBER":"990000000002","TAX_ID_COUNTRY":"sy"},` +
		`{"NATIONAL_ID_NUMBER":"N1","NATIONAL_ID_COUNTRY":"ru"},{"NATIONAL_ID_NUMBER":"N2"},` +
		`{"DRIVERS_LICENSE_NUMBER":"D1","DRIVERS_LICENSE_STATE":"CA"},{"DRIVERS_LICENSE_NUMBER":"D2"}`

	expectedIDs := []search.GovernmentID{
		{Type: search.GovernmentIDSSN, Identifier: "111-11-1111"},
		{Type: search.GovernmentIDSSN, Identifier: "222-22-2222"},
		{Type: search.GovernmentIDPassport, Country: "ru", Identifier: "RU111111"},
		{Type: search.GovernmentIDPassport, Identifier: "SY222222"}, // does not inherit "ru"
		{Type: search.GovernmentIDTax, Country: "ru", Identifier: "770000000001"},
		{Type: search.GovernmentIDTax, Country: "sy", Identifier: "990000000002"},
		{Type: search.GovernmentIDNational, Country: "ru", Identifier: "N1"},
		{Type: search.GovernmentIDNational, Identifier: "N2"},
		{Type: search.GovernmentIDDriversLicense, Country: "CA", Identifier: "D1"},
		{Type: search.GovernmentIDDriversLicense, Identifier: "D2"},
	}

	cases := []struct {
		name, record  string
		governmentIDs func(e search.Entity[search.Value]) []search.GovernmentID
	}{
		{
			name:          "person",
			record:        `{"RECORD_TYPE":"PERSON"},{"NAME_TYPE":"PRIMARY","NAME_FULL":"Ivan Petrov"}`,
			governmentIDs: func(e search.Entity[search.Value]) []search.GovernmentID { return e.Person.GovernmentIDs },
		},
		{
			name:          "organization",
			record:        `{"RECORD_TYPE":"ORGANIZATION"},{"NAME_TYPE":"PRIMARY","NAME_ORG":"Petrov Trading"}`,
			governmentIDs: func(e search.Entity[search.Value]) []search.GovernmentID { return e.Business.GovernmentIDs },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := `{"DATA_SOURCE":"T","RECORD_ID":"1","URL":"https://example.com/1","FEATURES":[` + tc.record + `,` + features + `]}`

			entities, err := ReadEntities(strings.NewReader(input), "test")
			require.NoError(t, err)
			require.Len(t, entities, 1)

			require.ElementsMatch(t, expectedIDs, tc.governmentIDs(entities[0]))
			require.Equal(t, []search.Address{
				{Line1: "1 Lenin St, Moscow"},
				{Line1: "5 Hamra St", City: "Damascus", Country: "sy"},
			}, entities[0].Addresses)
			require.Equal(t, []string{"+7 111", "+963 222"}, entities[0].Contact.PhoneNumbers)
			require.Equal(t, []string{"a@example.com", "b@example.com"}, entities[0].Contact.EmailAddresses)
			require.Equal(t, []string{"https://a.example.com", "https://b.example.com", "https://example.com/1"}, entities[0].Contact.Websites)
		})
	}
}

func TestReadEntities_FlatFieldsWithFeatures(t *testing.T) {
	// The flat passport and phone are also in FEATURES and must be kept once
	input := `{"DATA_SOURCE":"T","RECORD_ID":"1","RECORD_TYPE":"PERSON","NAME_FULL":"Ivan Petrov","PASSPORT_NUMBER":"RU111111","PASSPORT_COUNTRY":"ru","PHONE_NUMBER":"+7 111","FEATURES":[{"PASSPORT_NUMBER":"RU111111","PASSPORT_COUNTRY":"ru"},{"PASSPORT_NUMBER":"SY222222","PASSPORT_COUNTRY":"sy"},{"PHONE_NUMBER":"+7 111"}]}`

	entities, err := ReadEntities(strings.NewReader(input), "test")
	require.NoError(t, err)
	require.Len(t, entities, 1)
	require.Equal(t, []search.GovernmentID{
		{Type: search.GovernmentIDPassport, Country: "ru", Identifier: "RU111111"},
		{Type: search.GovernmentIDPassport, Country: "sy", Identifier: "SY222222"},
	}, entities[0].Person.GovernmentIDs)
	require.Equal(t, []string{"+7 111"}, entities[0].Contact.PhoneNumbers)
	require.Empty(t, entities[0].Addresses)
}

func TestReadEntities_InvalidJSON(t *testing.T) {
	_, err := ReadEntities(strings.NewReader("not json"), "test")
	require.Error(t, err)

	_, err = ReadEntities(strings.NewReader(`{"invalid": json}`), "test")
	require.Error(t, err)
}
