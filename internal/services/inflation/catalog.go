package inflation

// SourceBLSCPIU identifies BLS CPI-U, all items, not seasonally adjusted.
const SourceBLSCPIU = "bls-cpi-u"

// SourceBLSCPIUFirstYear is the first year the BLS CPI-U source publishes; no load asks for an earlier year.
const SourceBLSCPIUFirstYear = 1913

// SourceNotice is the BLS notice shown with values derived from its data.
const SourceNotice = "BLS.gov cannot vouch for the data or analyses derived from these data after the data have been retrieved from BLS.gov."

// AreaKind classifies a catalog area.
type AreaKind string

const (
	// AreaKindNational is the U.S. city average.
	AreaKindNational AreaKind = "national"
	// AreaKindRegion is a census region.
	AreaKindRegion AreaKind = "region"
	// AreaKindMetro is a metropolitan area.
	AreaKindMetro AreaKind = "metro"
)

// Area is one built-in CPI area a household may choose.
type Area struct {
	Code  string
	Label string
	Kind  AreaKind
}

// catalog lists the nation, then regions, then metro areas; entries are never removed.
var catalog = []Area{
	{Code: "0000", Label: "U.S. city average", Kind: AreaKindNational},
	{Code: "0100", Label: "Northeast", Kind: AreaKindRegion},
	{Code: "0200", Label: "Midwest", Kind: AreaKindRegion},
	{Code: "0300", Label: "South", Kind: AreaKindRegion},
	{Code: "0400", Label: "West", Kind: AreaKindRegion},
	{Code: "S11A", Label: "Boston", Kind: AreaKindMetro},
	{Code: "S12A", Label: "New York", Kind: AreaKindMetro},
	{Code: "S12B", Label: "Philadelphia", Kind: AreaKindMetro},
	{Code: "S23A", Label: "Chicago", Kind: AreaKindMetro},
	{Code: "S23B", Label: "Detroit", Kind: AreaKindMetro},
	{Code: "S24A", Label: "Minneapolis", Kind: AreaKindMetro},
	{Code: "S24B", Label: "St. Louis", Kind: AreaKindMetro},
	{Code: "S35A", Label: "Washington", Kind: AreaKindMetro},
	{Code: "S35B", Label: "Miami", Kind: AreaKindMetro},
	{Code: "S35C", Label: "Atlanta", Kind: AreaKindMetro},
	{Code: "S35D", Label: "Tampa", Kind: AreaKindMetro},
	{Code: "S35E", Label: "Baltimore", Kind: AreaKindMetro},
	{Code: "S37A", Label: "Dallas", Kind: AreaKindMetro},
	{Code: "S37B", Label: "Houston", Kind: AreaKindMetro},
	{Code: "S48A", Label: "Phoenix", Kind: AreaKindMetro},
	{Code: "S48B", Label: "Denver", Kind: AreaKindMetro},
	{Code: "S49A", Label: "Los Angeles", Kind: AreaKindMetro},
	{Code: "S49B", Label: "San Francisco", Kind: AreaKindMetro},
	{Code: "S49C", Label: "Riverside", Kind: AreaKindMetro},
	{Code: "S49D", Label: "Seattle", Kind: AreaKindMetro},
	{Code: "S49E", Label: "San Diego", Kind: AreaKindMetro},
	{Code: "S49F", Label: "Urban Hawaii", Kind: AreaKindMetro},
	{Code: "S49G", Label: "Urban Alaska", Kind: AreaKindMetro},
}

// Areas returns a copy of the catalog in its published order.
func Areas() []Area {
	return append([]Area(nil), catalog...)
}

// LookupArea returns the catalog entry for code.
func LookupArea(code string) (Area, bool) {
	for _, area := range catalog {
		if area.Code == code {
			return area, true
		}
	}
	return Area{}, false
}

// SeriesID returns the BLS CPI-U all-items, not seasonally adjusted series for an area code.
func SeriesID(areaCode string) string {
	return "CUUR" + areaCode + "SA0"
}
