package store

// reviewedAnnouncementEvidence is official delivery evidence for 2026-27
// budget announcements. Every item was opened and its figures checked against
// the document on 27 Nov 2026 (scanned Tamil releases by OCR); the review queue
// adds more. News is never used.
var reviewedAnnouncementEvidence = []announcementSeed{
	{fiscalYear: "2026-27", registryID: "A-006", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-11-07", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr071126_1008.pdf", coverage: "full",
			summary: "DIPR release 1008 records that a Government Order was issued with guidelines and administrative sanction for the ₹2,000 crore Vetri Laptop Scheme, with ELCOT as the procurement agency."},
	}},
	{fiscalYear: "2026-27", registryID: "A-021", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-03-06", publisher: "Metropolitan Transport Corporation (Chennai)", url: "https://tntenders.gov.in/nicgep/app?component=%24DirectLink&page=FrontEndViewTender&service=direct&sp=SPlllq555K4j5DomnzsRJBw%3D%3D", coverage: "full",
			summary: "Operative tender 2026_MTC_671364_1 covers 1,000 AC 12-metre low-floor electric buses and allied electrical and civil infrastructure under a gross-cost contract."},
		{stage: "funded", date: "2026-11-09", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr091126_1015.pdf", coverage: "full",
			summary: "Release 1015 records directions to procure 1,000 AC electric buses under the gross-cost contract and confirms ₹500 crore for depot electrical and mechanical infrastructure."},
	}},
	{fiscalYear: "2026-27", registryID: "A-023", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-11-02", publisher: "Tamil Nadu Rural Development and Panchayat Raj Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/rd_e_ms_172_2026.pdf", coverage: "full",
			summary: "G.O. (Ms) 172 sanctions 70,000 houses and ₹3,500 crore, comprising ₹2,600 crore in State grant and ₹900 crore deducted from the State Finance Commission devolution for village panchayats."},
		{stage: "ordered", date: "2026-11-11", publisher: "Tiruvarur District Administration", url: "https://cdn.s3waas.gov.in/s3e46de7e1bcaaced9a54f1e9d0d2f800d/uploads/2026/11/17943980627778.pdf", coverage: "partial",
			summary: "District release 23 sets out eligibility and records an allocation to build 4,000 houses in Tiruvarur at ₹5.00 lakh per house."},
		{stage: "ordered", date: "2026-11-24", publisher: "Tiruvarur District Administration", url: "https://cdn.s3waas.gov.in/s3e46de7e1bcaaced9a54f1e9d0d2f800d/uploads/2026/11/17955117074352.pdf", coverage: "partial",
			summary: "District release 78 records allocations for 4,000 houses and schedules special Gram Sabha meetings in 430 village panchayats on 30 November to approve the selected lists."},
	}},
	{fiscalYear: "2026-27", registryID: "A-024", evidence: []evidenceSeed{
		{stage: "launched", date: "2026-10-06", publisher: "Salem District Administration", url: "https://cdn.s3waas.gov.in/s3c81e728d9d4c2f636f067f89cc14862c/uploads/2026/10/17912923032806.pdf", coverage: "partial",
			summary: "District release 672/2026 records TN-VETRI training for block development officers and instructs teams to assess hamlet needs from 7 to 17 October."},
		{stage: "launched", date: "2026-10-23", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://dipr.tn.gov.in/dipr_api/v1/uploads/tn_govt_press_release/DIPR_-_P.R.No.909_-_Hon_ble_Minister_for_Rural_Development_and_Water_Resources_-3rd_Regional_Conference_at_Madurai_Press_Release_-_Date.23.10.2026.pdf", coverage: "partial",
			summary: "Release 909 says TN-VETRI was introduced and reports district training on 5 October, block training on 6 October and completion of the 7–17 October hamlet-level appraisal."},
	}},
	{fiscalYear: "2026-27", registryID: "A-034", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-06-24", publisher: "Tamil Nadu Finance Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/fin_e_122_2026.pdf", coverage: "partial",
			summary: "Operative G.O. (Ms) 122 awards implementation for government employees and eligible family members to United India Insurance for 1 July 2026 to 30 June 2031, including a ₹12.00 lakh ceiling for specified illnesses."},
		{stage: "ordered", date: "2026-06-24", publisher: "Tamil Nadu Finance Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/fin_e_123_2026.pdf", coverage: "partial",
			summary: "Operative G.O. (Ms) 123 awards implementation for pensioners including spouses and family pensioners to United India Insurance."},
		{stage: "launched", date: "2026-11-12", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr121126_e_1047.pdf", coverage: "full",
			summary: "Release 1047 says new district coordinators took effect on 16 October, lists 2,992 approved procedures and 46 specified illnesses, and directs employees and pensioners to download scheme ID cards."},
	}},
	{fiscalYear: "2026-27", registryID: "A-045", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-02-12", publisher: "Tamil Nadu Transmission Corporation", url: "https://tnidb.tn.gov.in/media/tender_documents/t-2363-RFP.pdf", coverage: "full",
			summary: "Operative RFP T-2363 invites tariff-based bids for a package that includes a 765 kV double-circuit line from Kavathampalayam to the existing Ariyalur substation."},
	}},
	{fiscalYear: "2026-27", registryID: "A-049", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-03-13", publisher: "Chennai Metropolitan Water Supply and Sewerage Board", url: "https://tntenders.gov.in/nicgep/FrontEndFileDownloadServlet?marap=dXRwckVUdDBQN295eFoyZ2xWM1NoTnU0NWZhYmM0Wk1jdEE2endsakY1YklRR1A3RkFmWXNiSGJYd1NEL2svVkN5a2ZtSTZJa2hJeAplcEdzRnE1NURZWTVwU0pSOFBqajVIRFdObm1KVVcyWWxuV0cyRGNORVhWT1hTMUtvV0NxdW9PQ2pVbXhoMTA1U0tCU3hWTFNlUT09", coverage: "partial",
			summary: "The operative letter of acceptance for CNT/WSS/ICB/ADB/001/2025-26 awards the ring-main system and 10 years of operation and maintenance for INR 1564,59,20,986.65 including GST."},
		{stage: "launched", date: "2026-10-14", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://dipr.tn.gov.in/dipr_api/v1/uploads/tn_govt_press_release/DIPR-P.R.No.840-Hon_ble_CM_Pess_Release_-_MAWS_Dept_-_Laying_foundation_for_Ring_Pipe_in_Chennai_Corp_Areas_-Date_14.10.2026.pdf", coverage: "full",
			summary: "Release 840 records the foundation stone for the ₹3,108.55 crore system under ADB financing, including 91.20 km of ring main, 64.20 km of transfer and 2.65 km of pumping pipelines."},
	}},
	{fiscalYear: "2026-27", registryID: "A-064", evidence: []evidenceSeed{
		{stage: "delivering", date: "2026-11-13", publisher: "Tamil Nadu Social Justice Department via DIPR", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr131126_1049.pdf", coverage: "partial",
			summary: "Release 1049 reports ₹30.24 crore released for tuition and other expenses to 84 students out of 366 sanctioned for the 2026–27 academic year."},
	}},
	{fiscalYear: "2026-27", registryID: "A-074", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-10-06", publisher: "Tamil Nadu Government Gazette", url: "https://stationeryprinting.tn.gov.in/extraordinary/2026/436_Ex_II_1_2026.pdf", coverage: "partial",
			summary: "G.O. (Ms) 29 prescribes beneficiary identification for a scheme providing an 8-gram, 22-karat coin and silk saree to eligible women."},
		{stage: "ordered", date: "2026-11-04", publisher: "Tamil Nadu Social Welfare and Women Empowerment Department", url: "https://tntenders.gov.in/nicgep/app?component=%24DirectLink&page=FrontEndViewTender&service=direct&sp=SC6RmBWAJzzl4lZgYxdGGXQ%3D%3D", coverage: "partial",
			summary: "Tender 2026_SWWED_721535_1 calls for 8-gram, 22-carat gold coins for Annan Seer, with bid opening scheduled for 7 December."},
		{stage: "ordered", date: "2026-11-04", publisher: "Tamil Nadu Social Welfare and Women Empowerment Department", url: "https://tntenders.gov.in/nicgep/app?component=%24DirectLink&page=FrontEndViewTender&service=direct&sp=S4Ct16fUbjgxfIVbnVnsU5w%3D%3D", coverage: "partial",
			summary: "Tender 2026_SWWED_721592_1 calls for silk sarees for Annan Seer, with bid opening scheduled for 8 December."},
		{stage: "ordered", date: "2026-11-17", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr171126_1078.pdf", coverage: "full",
			summary: "Release 1078 publishes application rules, including the ₹2.5 lakh annual family income ceiling, PDS family-card listing and marriage registration within 15 days."},
	}},
	{fiscalYear: "2026-27", registryID: "A-075", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-07-15", publisher: "Tamil Nadu Social Welfare and Women Empowerment Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/swwe_t_20_2026.pdf", coverage: "full",
			summary: "Operative G.O. (Ms) 20 extends breakfast to Classes VI–VIII and states 15,14,274 students at 15,454 schools and sanctions ₹217,63,09,395 for the 2026–27 expansion."},
		{stage: "launched", date: "2026-09-22", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr220926_713.pdf", coverage: "full",
			summary: "Release 713 records launch at Gandhi Gramam school and projects 15.30 lakh more pupils in 7,537 additional schools, with ₹217.63 crore additional funding and ₹724 crore overall."},
		{stage: "delivering", date: "2026-10-28", publisher: "Tiruvallur District Administration", url: "https://cdn.s3waas.gov.in/s39431c87f273e507e6040fcb07dcb4509/uploads/2026/10/17932523294381.pdf", coverage: "partial",
			summary: "District release 647 reports breakfast being served to 1,00,575 students in 1,473 schools and says the Classes VI–VIII expansion covers about 45,000 additional students."},
	}},
	{fiscalYear: "2026-27", registryID: "A-078", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-06-23", publisher: "Tamil Nadu Health and Family Welfare Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/hfw_e_166_ms_2026.pdf", coverage: "full",
			summary: "Operative G.O. (Ms) 166 grants administrative and financial sanction and sets eligibility and distribution rules for a 1-gram ring per eligible newborn in Government facilities."},
		{stage: "ordered", date: "2026-08-21", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://dipr.tn.gov.in/dipr_api/v1/uploads/tn_govt_press_release/DIPR-P.R.No.570_-_Health__Medical_Education_and_Family_Welfare_Dept_Press_Release_-_Date.21.08.2026.pdf", coverage: "partial",
			summary: "Release 570 reports an order for 4,41,667 one-gram rings and first supply orders for 1,28,499 rings after the 14 July tender."},
		{stage: "launched", date: "2026-09-28", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr280926_749.pdf", coverage: "partial",
			summary: "Release 749 records ring handovers at the Madurai launch, ₹755.83 crore allocated and retrospective distribution starting for about 1.07 lakh births via 102 hubs outside two by-election districts."},
		{stage: "delivering", date: "2026-10-24", publisher: "Tenkasi District Administration", url: "https://cdn.s3waas.gov.in/s37cbbc409ec990f19c78c75bd1e06f215/uploads/2026/10/17930781251543.pdf", coverage: "partial",
			summary: "District release 237 reports 1533 newborns benefited from 28 September through 23 October."},
		{stage: "delivering", date: "2026-10-31", publisher: "Dindigul District Administration", url: "https://cdn.s3waas.gov.in/s3f74909ace68e51891440e4da0b65a70c/uploads/2026/10/17934548861542.pdf", coverage: "partial",
			summary: "District release 84/2026 reports 1,086 mothers received a 1-gram ring for their newborn between 29 September and 30 October."},
	}},
	{fiscalYear: "2026-27", registryID: "A-088", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-10-13", publisher: "Tamil Nadu Animal Husbandry, Dairying, Fisheries and Fishermen Welfare Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/ahf_e_06_4D_2026.pdf", coverage: "partial",
			summary: "G.O. (4D) 06 approves ₹57.00 crore and 100% subsidy for 10,000 crossbred milch cows to eligible rural women in 2026–27."},
		{stage: "ordered", date: "2026-11-17", publisher: "Tamil Nadu Government Gazette", url: "https://www.stationeryprinting.tn.gov.in/extraordinary/2026/493_Ex_II_1_2026.pdf", coverage: "partial",
			summary: "Gazette 493 publishes Aadhaar and alternative identification rules for the Distribution of Milch Cows at No Cost Scheme."},
	}},
	{fiscalYear: "2026-27", registryID: "A-100", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-05-26", publisher: "Tamil Nadu Electricity Regulatory Commission", url: "https://tnerc.tn.gov.in/Orders/files/TO-Order%20No%20270520261449.pdf", coverage: "full",
			summary: "Operative Order 5 of 2026 cites Energy G.O. (Ms) 50 and approves ₹1,545.14 crore for 200 free units for qualifying domestic users for 10 May 2026 to 31 March 2027."},
		{stage: "launched", date: "2026-08-21", publisher: "Tamil Nadu Energy Department", url: "https://cms.tn.gov.in/cms_migrated/document/docfiles/energy_e_pn_2026_27.pdf", coverage: "full",
			summary: "The FY 2026–27 Policy Note, printed page 10, confirms the enhanced entitlement came into effect on 10 May 2026 for qualifying domestic users and gives an eligible population of about 2.23 crore."},
	}},
	{fiscalYear: "2026-27", registryID: "A-104", evidence: []evidenceSeed{
		{stage: "launched", date: "2026-10-23", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr231026_911.pdf", coverage: "partial",
			summary: "Release 911 records allotment orders handed to 195 Chitra Nagar families for newly built Kotturpuram units and outlines 12,648 units planned for reconstruction across 20 sites."},
		{stage: "announced", date: "2026-11-12", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://dipr.tn.gov.in/dipr_api/v1/uploads/tn_govt_press_release/DIPR-P.R.No.1031-Hon_ble_CM_Press_Release_-_TNUHDB_-_Construction_of_9_New_Housing_Projects_-Date_12.11.2026.pdf", coverage: "partial",
			summary: "Release 1031 reports approval for 6,157 TNUHDB apartments in nine Chennai project areas at an estimated ₹1,401.75 crore."},
	}},
	{fiscalYear: "2026-27", registryID: "A-105", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-10-12", publisher: "Tamil Nadu Municipal Administration and Water Supply Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/maws_e_182_2026.pdf", coverage: "full",
			summary: "G.O. (Ms) 182 issues implementation guidelines for CMIUDM 2026–2031, covering all urban local bodies and envisaging ₹1.5 lakh crore in investment over five years."},
		{stage: "ordered", date: "2026-10-28", publisher: "Tamil Nadu Municipal Administration and Water Supply Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/maws_e_21_2026.pdf", coverage: "partial",
			summary: "G.O. (4D) 21 sanctions 680 projects in Greater Chennai Corporation at an approved project cost of ₹138.11 crore."},
		{stage: "ordered", date: "2026-10-28", publisher: "Tamil Nadu Municipal Administration and Water Supply Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/maws_e_22_2026.pdf", coverage: "partial",
			summary: "G.O. (4D) 22 sanctions 1513 projects in municipalities and corporations at an approved project cost of ₹154.05 crore."},
		{stage: "ordered", date: "2026-10-28", publisher: "Tamil Nadu Municipal Administration and Water Supply Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/maws_e_23_2026.pdf", coverage: "partial",
			summary: "G.O. (4D) 23 sanctions 687 projects in town panchayats at an approved project cost of ₹84.49 crore."},
		{stage: "ordered", date: "2026-11-18", publisher: "Tamil Nadu Municipal Administration and Water Supply Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/G%20O%20(4D)%20No%2027.pdf", coverage: "partial",
			summary: "G.O. (4D) 27 sanctions 730 more projects in municipalities and corporations at a total project cost of ₹132.333 crore."},
		{stage: "ordered", date: "2026-11-18", publisher: "Tamil Nadu Municipal Administration and Water Supply Department", url: "https://cms.tn.gov.in/cms_migrated/document/GO/G%20O%20(4D)%20No%2028.pdf", coverage: "partial",
			summary: "G.O. (4D) 28 sanctions 874 more projects in town panchayats at an approved project cost of ₹254.58 crore."},
	}},
	{fiscalYear: "2026-27", registryID: "A-107", evidence: []evidenceSeed{
		{stage: "ordered", date: "2026-11-18", publisher: "Directorate of Information and Public Relations (DIPR)", url: "https://cms.tn.gov.in/cms_migrated/document/press_release/pr181126_1085.pdf", coverage: "partial",
			summary: "DIPR release 1085 reports administrative sanction of ₹6,513.18 crore for 2,221 road works over 4,126.39 km under G.O. (Ms) 85 of 16 November."},
	}},
}
