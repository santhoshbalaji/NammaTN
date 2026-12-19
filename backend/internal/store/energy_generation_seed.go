package store

// curatedGenerationStations is a hand-curated set of Tamil Nadu's major power
// stations, seeded when power_generation is empty. Figures are NAMEPLATE
// installed capacity (MW) drawn from public capacity statements — resync-proof
// (source 'curated', bucket B in docs/nrd-hrm-departmental-portals.md §10), not
// drift-prone live output. CommissionedYear is the first-unit commissioning
// year (round, stable public fact). Coordinates are approximate station
// locations for the map; jurisdiction (district/taluk) is resolved by PostGIS
// after seeding.
//
// This is a representative set of the state's major stations, not an exhaustive
// register of every small/private IPP; officials and a future CEA/TNGIS layer
// extend it. On conflict the TNGIS syncer's rows use a different (source,
// source_ref) so these curated rows are never clobbered.
var curatedGenerationStations = []GenerationInput{
	// ── Thermal (coal) ──
	{SourceRef: "gen:north-chennai-tps", Name: "North Chennai Thermal Power Station", FuelType: "thermal", Utility: "TNPGCL", InstalledMW: f(2630), CommissionedYear: yr(1995), Latitude: 13.261, Longitude: 80.323, Source: "curated"},
	{SourceRef: "gen:mettur-tps", Name: "Mettur Thermal Power Station", FuelType: "thermal", Utility: "TNPGCL", InstalledMW: f(1440), CommissionedYear: yr(1987), Latitude: 11.786, Longitude: 77.801, Source: "curated"},
	{SourceRef: "gen:tuticorin-tps", Name: "Tuticorin Thermal Power Station", FuelType: "thermal", Utility: "TNPGCL", InstalledMW: f(1050), CommissionedYear: yr(1979), Latitude: 8.762, Longitude: 78.183, Source: "curated"},
	{SourceRef: "gen:ennore-tps", Name: "Ennore Thermal Power Station", FuelType: "thermal", Utility: "TNPGCL", InstalledMW: f(450), CommissionedYear: yr(1970), Latitude: 13.231, Longitude: 80.322, Source: "curated"},
	{SourceRef: "gen:udangudi-tps", Name: "Udangudi Supercritical Thermal Power Station", FuelType: "thermal", Utility: "TNPGCL", InstalledMW: f(1320), CommissionedYear: yr(2024), Latitude: 8.436, Longitude: 78.061, Source: "curated"},
	{SourceRef: "gen:ntpc-vallur", Name: "NTPC Vallur Thermal Power Station", FuelType: "thermal", Utility: "NTPC", InstalledMW: f(1500), CommissionedYear: yr(2014), Latitude: 13.283, Longitude: 80.318, Source: "curated"},
	{SourceRef: "gen:ntpl-tuticorin", Name: "NLC Tamil Nadu Power (NTPL), Tuticorin", FuelType: "thermal", Utility: "NLC", InstalledMW: f(1000), CommissionedYear: yr(2015), Latitude: 8.769, Longitude: 78.201, Source: "curated"},
	{SourceRef: "gen:coastal-energen", Name: "Coastal Energen Thermal Power Plant, Tuticorin", FuelType: "thermal", Utility: "private", InstalledMW: f(1200), CommissionedYear: yr(2013), Latitude: 8.792, Longitude: 78.151, Source: "curated"},
	{SourceRef: "gen:itpcl-cuddalore", Name: "IL&FS Tamil Nadu Power (ITPCL), Cuddalore", FuelType: "thermal", Utility: "private", InstalledMW: f(1200), CommissionedYear: yr(2015), Latitude: 11.752, Longitude: 79.781, Source: "curated"},
	{SourceRef: "gen:opg-gummidipoondi", Name: "OPG Power Plant, Gummidipoondi", FuelType: "thermal", Utility: "private", InstalledMW: f(414), CommissionedYear: yr(2013), Latitude: 13.401, Longitude: 80.108, Source: "curated"},
	{SourceRef: "gen:ind-barath-tuticorin", Name: "IND-Barath Power Plant, Tuticorin", FuelType: "thermal", Utility: "private", InstalledMW: f(300), CommissionedYear: yr(2013), Latitude: 8.801, Longitude: 78.142, Source: "curated"},

	// ── Lignite ──
	{SourceRef: "gen:neyveli-ts", Name: "Neyveli Thermal Power Station (NLC)", FuelType: "lignite", Utility: "NLC", InstalledMW: f(2490), CommissionedYear: yr(1962), Latitude: 11.606, Longitude: 79.474, Source: "curated"},
	{SourceRef: "gen:nlc-nntps", Name: "NLC New Neyveli Thermal Power Station", FuelType: "lignite", Utility: "NLC", InstalledMW: f(1000), CommissionedYear: yr(2021), Latitude: 11.545, Longitude: 79.487, Source: "curated"},
	{SourceRef: "gen:st-cms-neyveli", Name: "ST-CMS Lignite Power Plant, Neyveli", FuelType: "lignite", Utility: "private", InstalledMW: f(250), CommissionedYear: yr(2002), Latitude: 11.590, Longitude: 79.470, Source: "curated"},

	// ── Nuclear ──
	{SourceRef: "gen:kudankulam-npp", Name: "Kudankulam Nuclear Power Plant", FuelType: "nuclear", Utility: "NPCIL", InstalledMW: f(2000), CommissionedYear: yr(2013), Latitude: 8.168, Longitude: 77.712, Source: "curated"},
	{SourceRef: "gen:madras-aps", Name: "Madras Atomic Power Station (Kalpakkam)", FuelType: "nuclear", Utility: "NPCIL", InstalledMW: f(440), CommissionedYear: yr(1984), Latitude: 12.558, Longitude: 80.175, Source: "curated"},

	// ── Gas ──
	{SourceRef: "gen:valuthur-gas", Name: "Valuthur Gas Turbine Power Station", FuelType: "gas", Utility: "TNPGCL", InstalledMW: f(187), CommissionedYear: yr(1998), Latitude: 9.417, Longitude: 78.808, Source: "curated"},
	{SourceRef: "gen:basin-bridge-gt", Name: "Basin Bridge Gas Turbine Station", FuelType: "gas", Utility: "TNPGCL", InstalledMW: f(120), CommissionedYear: yr(1998), Latitude: 13.108, Longitude: 80.271, Source: "curated"},
	{SourceRef: "gen:kuttalam-gt", Name: "Kuttalam Gas Turbine Power Station", FuelType: "gas", Utility: "TNPGCL", InstalledMW: f(101), CommissionedYear: yr(2000), Latitude: 11.130, Longitude: 79.540, Source: "curated"},
	{SourceRef: "gen:ppn-power", Name: "PPN Power Plant, Pillaiperumalnallur", FuelType: "gas", Utility: "private", InstalledMW: f(330), CommissionedYear: yr(2001), Latitude: 10.930, Longitude: 79.830, Source: "curated"},

	// ── Hydro ──
	{SourceRef: "gen:kadamparai-psh", Name: "Kadamparai Pumped Storage Hydro", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(400), CommissionedYear: yr(1987), Latitude: 10.362, Longitude: 76.953, Source: "curated"},
	{SourceRef: "gen:kundah-hes", Name: "Kundah Hydro Electric Scheme", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(585), CommissionedYear: yr(1962), Latitude: 11.350, Longitude: 76.600, Source: "curated"},
	{SourceRef: "gen:mettur-hydro", Name: "Mettur Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(200), CommissionedYear: yr(1966), Latitude: 11.795, Longitude: 77.802, Source: "curated"},
	{SourceRef: "gen:lower-periyar-hes", Name: "Lower Periyar Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(180), CommissionedYear: yr(1989), Latitude: 9.900, Longitude: 77.220, Source: "curated"},
	{SourceRef: "gen:pykara-ultimate", Name: "Pykara Ultimate Stage Hydro (PUSHEP)", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(150), CommissionedYear: yr(2004), Latitude: 11.420, Longitude: 76.560, Source: "curated"},
	{SourceRef: "gen:kodayar-hes", Name: "Kodayar Hydro Electric Scheme", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(100), CommissionedYear: yr(1962), Latitude: 8.350, Longitude: 77.350, Source: "curated"},
	{SourceRef: "gen:sholayar-hydro", Name: "Sholayar Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(95), CommissionedYear: yr(1971), Latitude: 10.325, Longitude: 76.752, Source: "curated"},
	{SourceRef: "gen:aliyar-hes", Name: "Aliyar Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(60), CommissionedYear: yr(1966), Latitude: 10.480, Longitude: 76.970, Source: "curated"},
	{SourceRef: "gen:pykara-hes", Name: "Pykara Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(59), CommissionedYear: yr(1932), Latitude: 11.425, Longitude: 76.545, Source: "curated"},
	{SourceRef: "gen:papanasam-hes", Name: "Papanasam Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(56), CommissionedYear: yr(1944), Latitude: 8.705, Longitude: 77.355, Source: "curated"},
	{SourceRef: "gen:moyar-hes", Name: "Moyar Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(36), CommissionedYear: yr(1958), Latitude: 11.555, Longitude: 76.850, Source: "curated"},
	{SourceRef: "gen:sarkarpathy-hes", Name: "Sarkarpathy Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(30), CommissionedYear: yr(1966), Latitude: 10.420, Longitude: 76.900, Source: "curated"},
	{SourceRef: "gen:servalar-hes", Name: "Servalar Hydro Electric Power Station", FuelType: "hydro", Utility: "TNGECL", InstalledMW: f(20), CommissionedYear: yr(1985), Latitude: 8.680, Longitude: 77.300, Source: "curated"},

	// ── Wind ──
	{SourceRef: "gen:muppandal-wind", Name: "Muppandal Wind Farm", FuelType: "wind", Utility: "private", InstalledMW: f(1500), CommissionedYear: yr(1990), Latitude: 8.254, Longitude: 77.547, Source: "curated"},

	// ── Solar ──
	{SourceRef: "gen:kamuthi-solar", Name: "Kamuthi Solar Power Project", FuelType: "solar", Utility: "private", InstalledMW: f(648), CommissionedYear: yr(2016), Latitude: 9.351, Longitude: 78.393, Source: "curated"},
	{SourceRef: "gen:nlc-solar-neyveli", Name: "NLC Solar Power Plant, Neyveli", FuelType: "solar", Utility: "NLC", InstalledMW: f(140), CommissionedYear: yr(2017), Latitude: 11.600, Longitude: 79.450, Source: "curated"},
}

// f returns a pointer to a float64 literal (compact seed helper).
func f(v float64) *float64 { return &v }

// yr returns a pointer to an int commissioning-year literal (compact seed helper).
func yr(v int) *int { return &v }
