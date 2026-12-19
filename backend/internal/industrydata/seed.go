// Package industrydata embeds reviewed starter snapshots for the Industries
// Observatory. The live importers update the same source-owned records; these
// snapshots make a fresh development install useful without network access.
package industrydata

import _ "embed"

// UDYAMTotalCSV is the district-wise UDYAM registration snapshot published by
// the Ministry of MSME through data.gov.in.
//
//go:embed udyam_total.csv
var UDYAMTotalCSV []byte

// UDYAMManufacturingCSV is the independently published manufacturing-activity
// snapshot. It must not be added to the services snapshot because publication
// timing and activity classification can overlap.
//
//go:embed udyam_manufacturing.csv
var UDYAMManufacturingCSV []byte

// UDYAMServicesCSV is the independently published services-activity snapshot.
//
//go:embed udyam_services.csv
var UDYAMServicesCSV []byte

// DistrictIncomeCSV contains DES 2023-24 provisional current-price GDDP,
// manufacturing GVA, and per-capita income values (original units preserved).
//
//go:embed district_income_2023_24.csv
var DistrictIncomeCSV []byte

// SIPCOTLandCSV contains the public industrial/commercial land table captured
// on 2026-11-26 (63 parks). lgd_code is the park's current district: Siruseri
// is in Chengalpattu and the Ranipet/Panapakkam parks in Ranipet, although
// SIPCOT still prints Kancheepuram / Vellore (source_district keeps its text).
// The daily refresh updates the same source-owned sites.
//
//go:embed sipcot_land_2026_11_26.csv
var SIPCOTLandCSV []byte

// SIPCOTParkRegisterCSV is the official register of the 54 existing SIPCOT
// industrial parks (with total extent in acres and the SEZ area inside each
// park) from the IIP&C Department Policy Note 2026-27, PDF pages 63-66. It is a
// different list from the SIPCOT land-availability portal (SIPCOTLandCSV): the
// portal splits parks into phases and lists only plots with land on offer.
//
//go:embed sipcot_parks_policy_note_2026_27.csv
var SIPCOTParkRegisterCSV []byte
