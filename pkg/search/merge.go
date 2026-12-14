package search

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/adamdecaf/merge"
)

func Merge[T Value](entities []Entity[T]) []Entity[T] {
	// pre-group entities so merge doesn't have to
	grouped := make(map[string][]Entity[T])

	for idx := range entities {
		key := getMergeKey(entities[idx])

		grouped[key] = append(grouped[key], entities[idx])
	}

	out := make([]Entity[T], 0, len(grouped))
	for _, values := range grouped {
		if len(values) == 0 {
			continue
		}

		var acc Entity[T]
		for idx := range values {
			acc = acc.merge(values[idx])
		}

		out = append(out, acc.Normalize())
	}
	return out
}

func getMergeKey[T Value](entity Entity[T]) string {
	return strings.ToLower(fmt.Sprintf("%s/%s/%s", entity.Source, entity.SourceID, entity.Type))
}

func (e *Entity[T]) merge(other Entity[T]) Entity[T] {
	var out Entity[T]

	if e == nil {
		return other
	}
	if other.Name == "" {
		return *e
	}

	// Combine Name fields
	var altNames []string
	if e.Name != "" && other.Name != "" {
		altNames = append(altNames, other.Name)
	}
	out.Name = cmp.Or(e.Name, other.Name)

	// Merge Basic fields
	out.Type = cmp.Or(e.Type, other.Type)
	out.Source = cmp.Or(e.Source, other.Source)
	out.SourceID = cmp.Or(e.SourceID, other.SourceID)

	// Merge type fields
	if e.Person != nil || other.Person != nil {
		var ePerson, otherPerson Person
		if e.Person != nil {
			ePerson = *e.Person
		}
		if other.Person != nil {
			otherPerson = *other.Person
		}
		out.Person = &Person{
			Name:          cmp.Or(ePerson.Name, otherPerson.Name, e.Name),
			AltNames:      mergeStrings(altNames, ePerson.AltNames, otherPerson.AltNames),
			Gender:        cmp.Or(ePerson.Gender, otherPerson.Gender),
			BirthDate:     cmp.Or(ePerson.BirthDate, otherPerson.BirthDate),
			PlaceOfBirth:  cmp.Or(ePerson.PlaceOfBirth, otherPerson.PlaceOfBirth),
			DeathDate:     cmp.Or(ePerson.DeathDate, otherPerson.DeathDate),
			Titles:        mergeStrings(ePerson.Titles, otherPerson.Titles),
			GovernmentIDs: mergeGovernmentIDs(ePerson.GovernmentIDs, otherPerson.GovernmentIDs),
		}
	}

	if e.Business != nil || other.Business != nil {
		var eBusiness, otherBusiness Business
		if e.Business != nil {
			eBusiness = *e.Business
		}
		if other.Business != nil {
			otherBusiness = *other.Business
		}
		out.Business = &Business{
			Name:          cmp.Or(eBusiness.Name, otherBusiness.Name, e.Name),
			AltNames:      mergeStrings(altNames, eBusiness.AltNames, otherBusiness.AltNames),
			Created:       cmp.Or(eBusiness.Created, otherBusiness.Created),
			Dissolved:     cmp.Or(eBusiness.Dissolved, otherBusiness.Dissolved),
			GovernmentIDs: mergeGovernmentIDs(eBusiness.GovernmentIDs, otherBusiness.GovernmentIDs),
		}
	}

	if e.Organization != nil || other.Organization != nil {
		var eOrg, otherOrg Organization
		if e.Organization != nil {
			eOrg = *e.Organization
		}
		if other.Organization != nil {
			otherOrg = *other.Organization
		}
		out.Organization = &Organization{
			Name:          cmp.Or(eOrg.Name, otherOrg.Name, e.Name),
			AltNames:      mergeStrings(altNames, eOrg.AltNames, otherOrg.AltNames),
			Created:       cmp.Or(eOrg.Created, otherOrg.Created),
			Dissolved:     cmp.Or(eOrg.Dissolved, otherOrg.Dissolved),
			GovernmentIDs: mergeGovernmentIDs(eOrg.GovernmentIDs, otherOrg.GovernmentIDs),
		}
	}

	if e.Aircraft != nil || other.Aircraft != nil {
		var eAircraft, otherAircraft Aircraft
		if e.Aircraft != nil {
			eAircraft = *e.Aircraft
		}
		if other.Aircraft != nil {
			otherAircraft = *other.Aircraft
		}
		out.Aircraft = &Aircraft{
			Name:         cmp.Or(eAircraft.Name, otherAircraft.Name, e.Name),
			AltNames:     mergeStrings(altNames, eAircraft.AltNames, otherAircraft.AltNames),
			Type:         cmp.Or(eAircraft.Type, otherAircraft.Type),
			Flag:         cmp.Or(eAircraft.Flag, otherAircraft.Flag),
			Built:        cmp.Or(eAircraft.Built, otherAircraft.Built),
			ICAOCode:     cmp.Or(eAircraft.ICAOCode, otherAircraft.ICAOCode),
			Model:        cmp.Or(eAircraft.Model, otherAircraft.Model),
			SerialNumber: cmp.Or(eAircraft.SerialNumber, otherAircraft.SerialNumber),
		}
	}

	if e.Vessel != nil || other.Vessel != nil {
		var eVessel, otherVessel Vessel
		if e.Vessel != nil {
			eVessel = *e.Vessel
		}
		if other.Vessel != nil {
			otherVessel = *other.Vessel
		}
		out.Vessel = &Vessel{
			Name:                   cmp.Or(eVessel.Name, otherVessel.Name, e.Name),
			AltNames:               mergeStrings(altNames, eVessel.AltNames, otherVessel.AltNames),
			IMONumber:              cmp.Or(eVessel.IMONumber, otherVessel.IMONumber),
			Type:                   cmp.Or(eVessel.Type, otherVessel.Type),
			Flag:                   cmp.Or(eVessel.Flag, otherVessel.Flag),
			Built:                  cmp.Or(eVessel.Built, otherVessel.Built),
			Model:                  cmp.Or(eVessel.Model, otherVessel.Model),
			Tonnage:                cmp.Or(eVessel.Tonnage, otherVessel.Tonnage),
			MMSI:                   cmp.Or(eVessel.MMSI, otherVessel.MMSI),
			CallSign:               cmp.Or(eVessel.CallSign, otherVessel.CallSign),
			GrossRegisteredTonnage: cmp.Or(eVessel.GrossRegisteredTonnage, otherVessel.GrossRegisteredTonnage),
			Owner:                  cmp.Or(eVessel.Owner, otherVessel.Owner),
		}
	}

	// Merge Contact
	out.Contact.EmailAddresses = mergeStrings(e.Contact.EmailAddresses, other.Contact.EmailAddresses)
	out.Contact.PhoneNumbers = mergeStrings(e.Contact.PhoneNumbers, other.Contact.PhoneNumbers)
	out.Contact.FaxNumbers = mergeStrings(e.Contact.FaxNumbers, other.Contact.FaxNumbers)
	out.Contact.Websites = mergeStrings(e.Contact.Websites, other.Contact.Websites)
	out.Contact.Domains = mergeStrings(e.Contact.Domains, other.Contact.Domains)

	out.Addresses = mergeAddresses(e.Addresses, other.Addresses)
	out.CryptoAddresses = mergeCryptoAddresses(e.CryptoAddresses, other.CryptoAddresses)
	out.SwiftBICs = mergeStrings(e.SwiftBICs, other.SwiftBICs)

	out.Affiliations = mergeAffiliations(e.Affiliations, other.Affiliations)
	out.HistoricalInfo = mergeHistoricalInfo(e.HistoricalInfo, other.HistoricalInfo)

	if e.SanctionsInfo != nil || other.SanctionsInfo != nil {
		var eInfo, otherInfo SanctionsInfo
		if e.SanctionsInfo != nil {
			eInfo = *e.SanctionsInfo
		}
		if other.SanctionsInfo != nil {
			otherInfo = *other.SanctionsInfo
		}
		out.SanctionsInfo = &SanctionsInfo{
			Programs:    mergeStrings(eInfo.Programs, otherInfo.Programs),
			Secondary:   eInfo.Secondary || otherInfo.Secondary,
			Description: cmp.Or(eInfo.Description, otherInfo.Description),
		}
	}

	out.SourceData = other.SourceData

	return out
}

func mergeStrings(ss ...[]string) []string {
	out := merge.Slices(
		func(s string) string {
			return strings.ToLower(s)
		},
		nil,
		ss...,
	)

	if len(out) == 0 {
		return nil
	}

	return out
}

func mergeGovernmentIDs(ids1, ids2 []GovernmentID) []GovernmentID {
	out := merge.Slices(
		func(id GovernmentID) string {
			return strings.ToLower(fmt.Sprintf("%s/%s/%s", id.Country, id.Type, id.Identifier))
		},
		nil, // don't merge, just unique
		ids1, ids2,
	)

	if len(out) == 0 {
		return nil
	}

	return out
}

func mergeAddresses(a1, a2 []Address) []Address {
	// We're assuming that within two entities Line1 + Line2 is unique enough to be a unique address.
	// We want different Line1's and Line2's to be different addresses
	out := merge.Slices(
		func(addr Address) string {
			return strings.ToLower(fmt.Sprintf("%s/%s", addr.Line1, addr.Line2))
		},
		func(a1 *Address, a2 Address) {
			a1.Line1 = cmp.Or(a1.Line1, a2.Line1)
			a1.Line2 = cmp.Or(a1.Line2, a2.Line2)
			a1.City = cmp.Or(a1.City, a2.City)
			a1.PostalCode = cmp.Or(a1.PostalCode, a2.PostalCode)
			a1.State = cmp.Or(a1.State, a2.State)
			a1.Country = cmp.Or(a1.Country, a2.Country)
		},
		a1, a2,
	)

	if len(out) == 0 {
		return nil
	}

	return out
}

func mergeCryptoAddresses(c1, c2 []CryptoAddress) []CryptoAddress {
	out := merge.Slices(
		func(addr CryptoAddress) string {
			return strings.ToLower(fmt.Sprintf("%s/%s", addr.Currency, addr.Address))
		},
		nil, // don't merge, just unique
		c1, c2,
	)

	if len(out) == 0 {
		return nil
	}

	return out
}

func mergeAffiliations(a1, a2 []Affiliation) []Affiliation {
	out := merge.Slices(
		func(aff Affiliation) string {
			return strings.ToLower(fmt.Sprintf("%s/%s", aff.EntityName, aff.Type))
		},
		nil, // don't merge, just unique
		a1, a2,
	)

	if len(out) == 0 {
		return nil
	}

	return out
}

func mergeHistoricalInfo(h1, h2 []HistoricalInfo) []HistoricalInfo {
	out := merge.Slices(
		func(h HistoricalInfo) string {
			return strings.ToLower(fmt.Sprintf("%s/%s", h.Type, h.Value))
		},
		nil, // don't merge, just unique
		h1, h2,
	)

	if len(out) == 0 {
		return nil
	}

	return out
}
