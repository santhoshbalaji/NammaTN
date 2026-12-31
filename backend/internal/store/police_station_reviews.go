package store

// Checked by hand on 2026-12-31 against the official station lists and the
// public Contact Us pages of police.tn.gov.in (names, station codes, places on
// the map). Rules that work on names alone cannot tell these.

// reviewedStation says which office runs a station whose name differs from the
// official lists, or whose lists carry no station IDs (Chennai, Tambaram, Avadi).
type reviewedStation struct {
	key    string // source key
	unit   string // slug of the office in the official structure
	orgID  string // station ID in the official list, when it has one
	listed string // the name on the official page, which officer postings use
	name   string // shown instead of a name that says too little ("B 4")
}

var reviewedStations = []reviewedStation{
	{"osm:node/12459049285", "cp-avadi", "", "", ""},                                                                    // M5 Ennore Police Booth
	{"osm:way/1330398918", "cp-avadi", "", "", ""},                                                                      // T-1 Police Station
	{"tngis:police_stations:2", "cp-avadi", "", "Avadi", ""},                                                            // T6 Avadi
	{"tngis:police_stations:3", "cp-avadi", "", "Tank Factory", ""},                                                     // T7 Tank Factory
	{"tngis:police_stations:4", "cp-avadi", "", "Thirumullaivoyal", ""},                                                 // T10 Thirumullaivoyal
	{"tngis:police_stations:5", "cp-avadi", "", "Thirunindravur", ""},                                                   // T 11 Thirunindravur
	{"tngis:police_stations:6", "cp-avadi", "", "Pattabiram", ""},                                                       // T 9 Pattabiram
	{"tngis:police_stations:14", "cp-avadi", "", "Redhills", ""},                                                        // M4 Redhills
	{"tngis:police_stations:19", "cp-avadi", "", "SRMC", ""},                                                            // T15 SRMC
	{"tngis:police_stations:332", "cp-avadi", "", "Sholavaram", ""},                                                     // Solavaram
	{"tngis:police_stations:1229", "cp-avadi", "", "MM Colony", ""},                                                     // M2 Milk Colony
	{"tngis:police_stations:1231", "cp-avadi", "", "Ennore", ""},                                                        // M5 Ennore
	{"tngis:police_stations:1232", "cp-avadi", "", "Manali", ""},                                                        // M6 Manali
	{"tngis:police_stations:1233", "cp-avadi", "", "Manali New Town", ""},                                               // M7 Manali New Town
	{"tngis:police_stations:1234", "cp-avadi", "", "Sathangadu", ""},                                                    // M8 Sathangadu
	{"tngis:police_stations:1307", "cp-avadi", "", "Muthapudupet", ""},                                                  // T 8 Muthapudupet
	{"tngis:police_stations:1309", "cp-avadi", "", "Mangadu", ""},                                                       // T14 Mangadu
	{"tngis:police_stations:1310", "cp-avadi", "", "Poonamallee", ""},                                                   // T12 Poonamallee
	{"tngis:police_stations:1311", "cp-avadi", "", "Nazarethpet", ""},                                                   // T16 Nasaratpet
	{"tngis:police_stations:1312", "cp-avadi", "", "Ambattur", ""},                                                      // T1 Ambattur
	{"tngis:police_stations:1313", "cp-avadi", "", "Ambattur Estate", ""},                                               // T2 Ambattur Estate
	{"tngis:police_stations:1314", "cp-avadi", "", "Korattur", ""},                                                      // T3 Korattur
	{"tngis:police_stations:1315", "cp-avadi", "", "Thiruverkadu", ""},                                                  // T5 Thiruverkadu
	{"osm:node/12473949936", "cp-coimbatore", "", "", ""},                                                               // Out Post Police Station - Singanallur
	{"osm:node/1051328344", "cp-coimbatore", "", "", ""},                                                                // Womens Police Station, Coimbatore North
	{"tngis:police_stations:836", "cp-coimbatore", "70002332", "Variety Hall Road", ""},                                 // Varity Hall Road
	{"tngis:police_stations:837", "cp-coimbatore", "70002326", "Rathinapuri", ""},                                       // Rathnapuri
	{"osm:way/1090653956", "cp-greater-chennai", "", "", ""},                                                            // C1 Flower Bazaar Police Booth
	{"osm:way/1176848837", "cp-greater-chennai", "", "Kothavalchavadit", ""},                                            // C5 Kothavalchavadi Police Station
	{"osm:way/1095915240", "cp-greater-chennai", "", "", ""},                                                            // E3 Teynampet Police Assistance Booth
	{"osm:node/4449967759", "cp-greater-chennai", "", "", ""},                                                           // J.J Nagar Police Booth (V3)
	{"osm:node/8108600154", "cp-greater-chennai", "", "", ""},                                                           // R6 Police Booth
	{"tngis:police_stations:15", "cp-greater-chennai", "", "High Court", "B4 High Court"},                               // B 4
	{"tngis:police_stations:16", "cp-greater-chennai", "", "Govt. Royapettah Hospital", "E6 Govt. Royapettah Hospital"}, // E6
	{"tngis:police_stations:1212", "cp-greater-chennai", "", "Taramani", ""},                                            // J12 Taramani
	{"tngis:police_stations:1245", "cp-greater-chennai", "", "Ramapuram", "Ramapuram"},                                  // R11 Royala Nagar
	{"tngis:police_stations:1246", "cp-greater-chennai", "", "T.Nagar-AWPS", ""},                                        // W 25 T.Nagar Aw.P.S
	{"tngis:police_stations:1248", "cp-greater-chennai", "", "Tondiarpett", ""},                                         // H 3. Tondiarpet
	{"tngis:police_stations:1253", "cp-greater-chennai", "", "Korukkupett", ""},                                         // H 4. Korukkupet
	{"tngis:police_stations:1283", "cp-greater-chennai", "", "Madhuravoyal", ""},                                        // T4 Maduravoyal
	{"tngis:police_stations:1143", "cp-madurai", "70002440", "Mathichayam", ""},                                         // Mathichiyam
	{"tngis:police_stations:1153", "cp-madurai", "70002435", "Jaihindpuram", ""},                                        // Jaihindupuram
	{"tngis:police_stations:1197", "cp-madurai", "70002433", "Govt. Rajaji Hospital", ""},                               // Grh
	{"tngis:police_stations:1198", "cp-madurai", "70002444", "Sri Meenakshi Amman Temple", ""},                          // Temple L&O
	{"osm:node/4446403140", "cp-salem", "70002513", "Awps Ammapet", ""},                                                 // Women Ammapet W 2 Police Station
	{"osm:node/4446409862", "cp-salem", "70002514", "Awps Salem Town", ""},                                              // Women Salem Town W 1 Police Station
	{"tngis:police_stations:424", "cp-salem", "70002517", "Govt. Hospital", ""},                                         // GH_Campus
	{"tngis:police_stations:427", "cp-salem", "70002519", "Kannankuruchi", ""},                                          // Kannankurichi
	{"tngis:police_stations:460", "cp-salem", "70002525", "Salem Town", "Salem Town"},                                   // Salem_City
	{"osm:node/4450010503", "cp-tambaram", "", "Thazhambur", ""},                                                        // Thalambur
	{"tngis:police_stations:709", "cp-tambaram", "", "Guduvanchery", ""},                                                // Guduvancheri
	{"tngis:police_stations:1205", "cp-tambaram", "", "Semmancherry", ""},                                               // J10 Chemmanchery
	{"tngis:police_stations:1206", "cp-tambaram", "", "Kannagi Nagar", ""},                                              // J11 Kannagi Nagar
	{"tngis:police_stations:1211", "cp-tambaram", "", "Kanathur", ""},                                                   // J13 Kanathur
	{"tngis:police_stations:1217", "cp-tambaram", "", "Selaiyur", ""},                                                   // S 15 Selaiyur
	{"tngis:police_stations:1218", "cp-tambaram", "", "Tambaram", ""},                                                   // S11 Tambaram
	{"tngis:police_stations:1219", "cp-tambaram", "", "Chrompet", ""},                                                   // S13 Chrompet
	{"tngis:police_stations:1220", "cp-tambaram", "", "Peerkkankaranai", ""},                                            // S14 Peerkankaranai
	{"tngis:police_stations:1223", "cp-tambaram", "", "Pallikaranai", ""},                                               // S 10 Pallikaranai
	{"tngis:police_stations:1225", "cp-tambaram", "", "Chitlapakkam", ""},                                               // S12 Chitlapakkam
	{"tngis:police_stations:1226", "cp-tambaram", "", "Pallavaram", ""},                                                 // S5 Pallavaram
	{"tngis:police_stations:1227", "cp-tambaram", "", "Shankar Nagar", ""},                                              // S6 Sankar Nagar
	{"tngis:police_stations:1308", "cp-tambaram", "", "Kundrathur", ""},                                                 // T13 Kunrathur
	{"tngis:police_stations:80", "cp-tiruchirappalli", "70002598", "Edamalaipattipudur", ""},                            // E.Pudur
	{"tngis:police_stations:104", "cp-tiruchirappalli", "70002605", "Sessions Court", ""},                               // Session Court
	{"tngis:police_stations:200", "cp-tirunelveli", "70002579", "Tirunelveli Town", ""},                                 // Town PS
	{"tngis:police_stations:230", "cp-tirunelveli", "70002572", "Medical College Hospital", ""},                         // Tvmch PS
	{"tngis:police_stations:231", "cp-tirunelveli", "", "", ""},                                                         // Towncrime PS
	{"tngis:police_stations:232", "cp-tirunelveli", "", "", ""},                                                         // Palayamkottai Crime PS
	{"tngis:police_stations:233", "cp-tirunelveli", "70002578", "Tirunelveli Junction", ""},                             // Junction
	{"tngis:police_stations:948", "cp-tiruppur", "70002586", "Tiruppur Central", ""},                                    // Central P.S
	{"tngis:police_stations:970", "cp-tiruppur", "", "", ""},                                                            // Tiruppur Rural
	{"osm:way/1184563415", "district-chengalpattu", "", "", ""},                                                         // All Women's Police Station
	{"osm:node/4445352945", "district-chengalpattu", "", "", ""},                                                        // Chengalpatu AwPolice Station
	{"tngis:police_stations:698", "district-chengalpattu", "70000808", "Thirukazhukundram", ""},                         // Thirukalukundram
	{"tngis:police_stations:707", "district-chengalpattu", "70000800", "Maduranthakam", ""},                             // Maduranthagam
	{"tngis:police_stations:857", "district-coimbatore", "70000833", "Mettupalayam", ""},                                // Mettupalayamn
	{"tngis:police_stations:861", "district-coimbatore", "70000836", "Periyanaickenpalayam", ""},                        // Pn Palayam
	{"tngis:police_stations:865", "district-coimbatore", "70000842", "Sheikalmudis", ""},                                // Sheikalmudi
	{"tngis:police_stations:876", "district-coimbatore", "70000823", "Kadambarai", ""},                                  // Kadamparai
	{"tngis:police_stations:897", "district-cuddalore", "70000851", "Annamalainagar", "Annamalai Nagar"},                // Anna Nagar
	{"tngis:police_stations:902", "district-cuddalore", "70000863", "Cuddalore Nt", "Cuddalore New Town"},               // Cuddalore Nt
	{"tngis:police_stations:903", "district-cuddalore", "70000864", "Cuddalore Ot", "Cuddalore Old Town"},               // Cuddalore Ot
	{"tngis:police_stations:934", "district-cuddalore", "70000897", "Thirupathiripuliyur", ""},                          // Thiruppapuliyur
	{"tngis:police_stations:991", "district-kallakurichi", "70001018", "Chinnasalem", ""},                               // Chinnaselem
	{"tngis:police_stations:667", "district-kanniyakumari", "70001071", "Kollencode", ""},                               // Kollancode
	{"tngis:police_stations:646", "district-krishnagiri", "70001124", "Hosur", ""},                                      // Hosur Town
	{"tngis:police_stations:1159", "district-madurai", "70001164", "M.Chatrapatti", ""},                                 // Chattrapatti
	{"tngis:police_stations:1165", "district-madurai", "70001208", "Kallikudi", ""},                                     // Kalligudi
	{"tngis:police_stations:1169", "district-madurai", "70001162", "Koodakovil", ""},                                    // Koodakoil
	{"tngis:police_stations:1172", "district-madurai", "70001166", "Melavalavu", ""},                                    // Melavaluvu
	{"tngis:police_stations:1180", "district-madurai", "70001174", "Perungudi", ""},                                     // Perunkudi
	{"tngis:police_stations:606", "district-namakkal", "70001236", "Komarapalayam", ""},                                 // Kumarapalayam
	{"tngis:police_stations:419", "district-salem", "", "", ""},                                                         // Attur1
	{"tngis:police_stations:421", "district-salem", "70001423", "Idappadi", ""},                                         // Edapadi1
	{"tngis:police_stations:434", "district-salem", "70001432", "Macdonald Choultry", ""},                               // M_D_Choultry
	{"tngis:police_stations:1110", "district-sivagangai", "70001451", "Alagappapuram", ""},                              // Alagappuram
	{"tngis:police_stations:416", "district-thanjavur", "70001575", "Town West", "Thanjavur West"},                      // Tan West
	{"tngis:police_stations:574", "district-the-nilgiris", "70001284", "Ooty Town West", "Ooty Town West"},              // Town West
	{"tngis:police_stations:316", "district-thiruvallur", "70001764", "Kanakamma Chatram", ""},                          // K.K.Chatram
	{"tngis:police_stations:323", "district-thiruvallur", "70001769", "Pathirvedu", ""},                                 // Padhirivedu
	{"tngis:police_stations:324", "district-thiruvallur", "70001768", "Pallipattu", ""},                                 // Pallipet
	{"tngis:police_stations:328", "district-thiruvallur", "70001772", "Pothatturpet", ""},                               // Potadurpettai
	{"tngis:police_stations:329", "district-thiruvallur", "70001773", "Pullarambakkam", ""},                             // Pullarampakkam
	{"tngis:police_stations:279", "district-thoothukudi", "70001687", "Thoothukudi South", "Thoothukudi South"},         // Tuk South
	{"tngis:police_stations:92", "district-tiruchirappalli", "70001878", "Lalgudi", ""},                                 // Lalkudi
	{"tngis:police_stations:99", "district-tiruchirappalli", "70001884", "Pettaivaithalai", ""},                         // Pettavaithalai
	{"tngis:police_stations:106", "district-tiruchirappalli", "70001890", "Somarasampet", ""},                           // Somarasampettai
	{"tngis:police_stations:108", "district-tiruchirappalli", "70001891", "Thathaiyangar Pet", ""},                      // Thathaiyangarpettai
	{"tngis:police_stations:110", "district-tiruchirappalli", "70001892", "Thiruverumbur", ""},                          // Thiruverambur
	{"tngis:police_stations:115", "district-tiruchirappalli", "70001897", "Uppiliyapuram", ""},                          // Uppuliyapuram
	{"tngis:police_stations:116", "district-tiruchirappalli", "70001898", "Vaiyampatty", ""},                            // Valampatti
	{"tngis:police_stations:178", "district-tirunelveli", "70001719", "Suthamalli", ""},                                 // Suthamalai
	{"tngis:police_stations:184", "district-tirunelveli", "70001724", "Uvari", ""},                                      // Ovari
	{"tngis:police_stations:195", "district-tirunelveli", "70001707", "Moondradaippu", ""},                              // Moonradaippu
	{"tngis:police_stations:215", "district-tirunelveli", "70001697", "Devarkulam", ""},                                 // Thevarkulam
	{"tngis:police_stations:216", "district-tirunelveli", "70001721", "Thirukkurungudi", ""},                            // Thirukkarangudi
	{"tngis:police_stations:229", "district-tirunelveli", "70001716", "Seethaparpanallur", ""},                          // Seethaparbanallur
	{"tngis:police_stations:949", "district-tiruppur", "70001729", "Alangiam", ""},                                      // Alankiyam
	{"tngis:police_stations:957", "district-tiruppur", "70001742", "Kamanaickenpalayam", ""},                            // Kamanacikenpalayam
	{"tngis:police_stations:968", "district-tiruppur", "70001754", "Uthukuli", ""},                                      // Uthukuzhi
	{"tngis:police_stations:986", "district-villupuram", "70001932", "Auroville", ""},                                   // Auruvile
	{"osm:node/10968036587", "railway-chennai", "70002366", "Grp - Salem", ""},                                          // Government Railway Police Station
	{"osm:way/1381963782", "railway-chennai", "70002371", "Grp - Udhagamandalam", ""},                                   // Railway Police Station
	{"osm:node/1909667210", "railway-tiruchirappalli", "70002387", "Grp - Tenkasi", ""},                                 // Railway police station
}

// reviewedStationMerges are two entries of one station that carry no common
// official ID, or lie too far apart for the automatic rule. takePoint: the
// dropped entry has the right place on the map.
var reviewedStationMerges = []struct {
	keep, drop string // source keys
	takePoint  bool
}{
	{"tngis:police_stations:835", "osm:node/13001849060", true},    // R.S.Puram: the government map swapped it with Peelamedu
	{"tngis:police_stations:838", "osm:node/12473835683", true},    // Peelamedu
	{"tngis:police_stations:458", "osm:node/4446290798", false},    // Ammapet: 2 km apart, same address
	{"tngis:police_stations:703", "osm:way/1182101834", false},     // Chengalpattu Town ← D1 Chengalpattu Police Station
	{"tngis:police_stations:709", "osm:way/355104205", false},      // Guduvancheri ← D3 Guduvancheri Police Station
	{"tngis:police_stations:709", "osm:node/4445363957", false},    // Guduvancheri ← Guduvancherry Police Station
	{"tngis:police_stations:710", "osm:node/4449998376", false},    // Maraimalai Nagar ← D6 Police Station
	{"tngis:police_stations:1213", "osm:node/339282419", false},    // S1 St. Thomas Mount ← B1 Saint Thomas Mount PS
	{"tngis:police_stations:717", "osm:node/2375997491", false},    // Mamallapuram ← Police, Mamallapuram
	{"tngis:police_stations:723", "osm:node/4446991785", false},    // Thiruporur ← Thiroporur Police Station
	{"tngis:police_stations:1218", "osm:node/4446984572", false},   // S11 Tambaram ← Police Station S11
	{"tngis:police_stations:1223", "osm:node/3097014588", false},   // S 10 Pallikaranai ← S-10 Police Station (Pallikaranai)
	{"tngis:police_stations:1217", "osm:way/297495780", false},     // S 15 Selaiyur ← Selaiyur Police Station
	{"tngis:police_stations:1227", "osm:node/983961147", false},    // S6 Sankar Nagar ← S6 Shankar Nagar Police Station
	{"tngis:police_stations:1225", "osm:way/1531132888", false},    // S12 Chitlapakkam ← T-13 Chitlapakkam Police Station
	{"tngis:police_stations:708", "osm:node/4445488162", false},    // Otteri ← Otteri Police Station
	{"tngis:police_stations:1221", "osm:node/2086712180", false},   // S7 Madipakkam ← Madipalkam police stations
	{"tngis:police_stations:7", "osm:way/241007895", false},        // E4. Abiramapuram ← Abhiramapuram
	{"tngis:police_stations:1200", "osm:node/312025133", false},    // J2.Adyar ← Adyar J2
	{"tngis:police_stations:1312", "osm:way/835251736", false},     // T1 Ambattur ← Ambattur T1 Police Station
	{"tngis:police_stations:1298", "osm:way/217960575", false},     // D1.Triplicane ← D1 Triplicane Police Station
	{"tngis:police_stations:1304", "osm:way/1123051523", false},    // D2. Annasalai ← D2 Anna Salai (Mount Road) Poice Station
	{"tngis:police_stations:1263", "osm:way/217637688", false},     // B2 Esplanade ← Esplanade PS
	{"tngis:police_stations:1306", "osm:way/217767201", false},     // F4 Thousand Lights ← F4 Greams Road PS
	{"tngis:police_stations:1292", "osm:node/3195423909", false},   // G7 Chetpet ← Chetpet
	{"tngis:police_stations:1292", "osm:way/1122926992", false},    // G7 Chetpet ← G7 Chetpet Police Station
	{"tngis:police_stations:1203", "osm:way/1038741390", false},    // J3. Guindy ← Guindy J3 Police station
	{"tngis:police_stations:1247", "osm:way/1090950056", false},    // H 1. Washermenpet ← H1 Washermanpet Police Station
	{"tngis:police_stations:1299", "osm:node/966556101", false},    // F1. Chintadaripet ← Chintadripet
	{"tngis:police_stations:1205", "osm:node/5226262920", false},   // J10 Chemmanchery ← J-10 Semmenchery Police Station
	{"tngis:police_stations:1207", "osm:node/2587520257", false},   // J6. Thiruvanmiyur ← J6 Police Station
	{"tngis:police_stations:1209", "osm:node/2061123092", false},   // J9 Thuraipakkam ← J9 Police Station
	{"tngis:police_stations:1287", "osm:node/1948632616", false},   // K11 Cmbt ← K11 CMBT Police Station
	{"tngis:police_stations:1276", "osm:way/231052535", false},     // K4. Anna Nagar ← K4 Police Station
	{"tngis:police_stations:1239", "osm:node/389948945", false},    // R7 K.K. Nagar ← KK Nagar PS
	{"tngis:police_stations:1282", "osm:node/366075241", false},    // K10. Koyambedu ← Koyambedu Police Station
	{"tngis:police_stations:1235", "osm:node/250363729", false},    // R1. Mambalam ← Mambalam Police Station
	{"tngis:police_stations:1235", "osm:way/214356712", false},     // R1. Mambalam ← R1 Police Station
	{"tngis:police_stations:11", "osm:way/208569725", false},       // E1. Mylapore ← Mylapore E1 PS
	{"tngis:police_stations:1255", "osm:node/390852677", false},    // N4. Fishing Harbour ← N4 PS
	{"tngis:police_stations:1302", "osm:node/264481213", false},    // F3 Nungambakkam ← Nungambakkam F3 police station
	{"tngis:police_stations:1266", "osm:way/217920494", false},     // K5.Peravallur ← Peravallur Police Station
	{"tngis:police_stations:1295", "osm:way/211435479", false},     // G2 Periamet ← Periamet PS
	{"tngis:police_stations:1202", "osm:way/343141650", false},     // J1. Saidapet ← Police Station - J1 - Saidapet
	{"tngis:police_stations:1245", "osm:node/1015569835", false},   // R11 Royala Nagar ← Ramapuram Police Station
	{"tngis:police_stations:13", "osm:node/259773441", false},      // E2 Royapettah ← Royapettah PS
	{"tngis:police_stations:1201", "osm:node/1711627907", false},   // J5. Sastri Nagar ← Shastri Nagar Police Station
	{"tngis:police_stations:1241", "osm:node/301949978", false},    // E3 Teynampet ← Teynampet E3 PS
	{"tngis:police_stations:1236", "osm:node/984217571", false},    // R8 Vadapalani ← Vadapalani Police station
	{"tngis:police_stations:1204", "osm:node/747616884", false},    // J7. Velachery ← Velachery
	{"tngis:police_stations:1204", "osm:node/8645780209", false},   // J7. Velachery ← Velachery Police Station
	{"tngis:police_stations:1237", "osm:node/411318042", false},    // R5 Virugambakkam ← Virugambakkam Police Station
	{"osm:way/1076586613", "osm:way/1116154383", false},            // B1. North Beach ← B1 North Beach Police Station
	{"osm:way/1176848837", "osm:way/1089863482", false},            // C5 Kothavalchavadi Police Station ← C5 Kothavalchavadi Police Station
	{"osm:way/1089835073", "tngis:police_stations:18", false},      // C3. Seven Wells ← C3
	{"tngis:police_stations:19", "osm:node/370969674", false},      // T15 SRMC ← T15 SRMC PS
	{"tngis:police_stations:19", "osm:node/1451946829", false},     // T15 SRMC ← Porur Police Station
	{"tngis:police_stations:19", "tngis:police_stations:1", false}, // T15 SRMC ← T15 SRMC
	{"tngis:police_stations:322", "osm:node/951833229", false},     // Minjur ← E6
	{"tngis:police_stations:3", "osm:node/1896342668", false},      // T7 Tank Factory ← HVF
	{"tngis:police_stations:5", "tngis:police_stations:17", true},  // T 11 Thirunindravur ← T 11
	{"tngis:police_stations:5", "osm:node/6354550885", false},      // T 11 Thirunindravur ← T-11 Tiruninravur Police Station
	{"tngis:police_stations:6", "osm:node/5226197960", false},      // T 9 Pattabiram ← T9 Police Station Pattabiram
	{"tngis:police_stations:691", "osm:node/7266279885", false},    // Vishnukanchi ← Police Station, Kancheepuram
	{"tngis:police_stations:711", "osm:node/4445204054", false},    // Manimangalam ← c3 police station Manimangalam
	{"tngis:police_stations:1308", "osm:way/1236765220", false},    // T13 Kunrathur ← T13 Kundrathur Police Station
	{"tngis:police_stations:1309", "osm:node/10741550765", false},  // T14 Mangadu ← Mangadu Police Station
	{"tngis:police_stations:724", "osm:node/4446993625", false},    // Uthiramerur ← Uthiranerur police station
	{"tngis:police_stations:834", "osm:node/1474803271", false},    // Bazaar ← B1 Police Station
	{"tngis:police_stations:841", "osm:node/1470432055", false},    // Race Course ← C2- Race Course Police Station, Coimbatore
	{"tngis:police_stations:877", "osm:node/1051328360", false},    // Katoor ← Kattor Police Station
	{"tngis:police_stations:863", "osm:node/308446629", false},     // Pollachi Town ← Police Station, Pollachi
	{"tngis:police_stations:874", "osm:node/11411647470", false},   // Kottur ← Police Station, Kottur
	{"tngis:police_stations:837", "osm:node/12473970775", false},   // Rathnapuri ← Rathinapuri B-15 Police Station
	{"tngis:police_stations:1153", "osm:node/2442814216", false},   // Jaihindupuram ← Jaihindpuram Police Station
	{"tngis:police_stations:1180", "osm:way/1105182350", false},    // Perunkudi ← Perungudi Police Station
	{"tngis:police_stations:1156", "osm:node/4603492001", false},   // Teppakulam ← Police Station, Madurai
	{"tngis:police_stations:422", "osm:node/4305413795", false},    // Fairlands ← Alagapuram Police station
	{"tngis:police_stations:417", "osm:node/4446321544", false},    // Annathanapatti ← Annadanapatti B 4 Police Station
	{"tngis:police_stations:417", "osm:node/4517325389", false},    // Annathanapatti ← Annadhanapatti Police Station
	{"tngis:police_stations:427", "osm:node/4446337753", false},    // Kannankurichi ← Kannankurichi B 8 Police Station
	{"tngis:police_stations:460", "osm:node/4299434191", false},    // Salem_City ← Salem Town Police Station
	{"tngis:police_stations:109", "osm:node/2296700944", false},    // Thillainagar ← B2 Police Station
	{"tngis:police_stations:107", "osm:node/2152463911", false},    // Srirangam ← Police Srirangam
	{"tngis:police_stations:85", "osm:node/2214183884", false},     // Inamkulathur ← Police Station, Kulathur
	{"tngis:police_stations:113", "osm:node/7973358298", false},    // Thuvakudi ← Police Station, Thuvakudi
	{"tngis:police_stations:112", "osm:node/12287751638", false},   // Thuraiyur ← E4 Police Station, Thuraiyur
	{"tngis:police_stations:110", "osm:way/1535747119", false},     // Thiruverambur ← Thiruverumbur Police Station
	{"tngis:police_stations:961", "osm:node/6403262985", false},    // Madathukulam ← Police Station, Madathukulam
	{"tngis:police_stations:973", "osm:node/6209719671", false},    // Kangayam ← Kangeyam Police Station
	{"tngis:police_stations:909", "osm:node/9135062024", false},    // Kattumannarkoil ← Police Station, Kattumannarkoil
	{"tngis:police_stations:897", "osm:node/6029686231", false},    // Anna Nagar ← Police Station - Annamalai Nagar
	{"tngis:police_stations:902", "osm:node/5225891829", false},    // Cuddalore Nt ← Cuddalore New Town Police Station
	{"tngis:police_stations:903", "osm:node/4707055100", false},    // Cuddalore Ot ← Cuddalore old town station
	{"tngis:police_stations:934", "osm:way/396363992", false},      // Thiruppapuliyur ← Police Station, Cuddalore
	{"tngis:police_stations:930", "osm:node/11174459038", false},   // Sethiyathope ← J1 Sethiathoppu Police Station
	{"tngis:police_stations:825", "osm:node/6367890840", false},    // Palacode ← Police Station, Palacode
	{"tngis:police_stations:760", "osm:node/725513774", false},     // Perundurai ← Police Station, Perundurai
	{"tngis:police_stations:1011", "osm:node/3591907532", false},   // Tirukoilur ← Thirukovilur Police Station
	{"tngis:police_stations:991", "osm:node/7251517085", false},    // Chinnaselem ← Chinnasalem Police Station
	{"tngis:police_stations:667", "osm:node/1623278302", false},    // Kollancode ← Kollencode Police Station
	{"tngis:police_stations:665", "osm:node/2152043264", false},    // Kanya Kumari ← Police Station, Kanniyakumari
	{"tngis:police_stations:646", "osm:node/2344410073", true},     // Hosur Town ← Hosur Town Police Station
	{"tngis:police_stations:606", "osm:node/1974104672", false},    // Kumarapalayam ← Komarapalayam Police station
	{"tngis:police_stations:624", "osm:node/6169678221", false},    // Velur ← Paramathi velur police station
	{"tngis:police_stations:618", "osm:node/7161554515", false},    // Rasipuram ← Police Station Rasipuram
	{"tngis:police_stations:614", "osm:way/345483870", false},      // Namakkal ← Police Station, Namakkal
	{"tngis:police_stations:617", "osm:node/10200933102", false},   // Puthuchatram ← Puduchathiram Police station
	{"tngis:police_stations:617", "osm:node/10199917192", false},   // Puthuchatram ← Police Station, Navani
	{"tngis:police_stations:615", "osm:node/1668204092", false},    // Pallipalayam ← Police Station, Kumarapalayam
	{"tngis:police_stations:620", "osm:node/9022381123", false},    // Tiruchengode Rural ← கரட்டுப்பாளையம் காவல் நிலையம்
	{"tngis:police_stations:522", "osm:node/5079397452", false},    // Mandaiyur ← Mandiyur Police Station
	{"tngis:police_stations:483", "osm:node/4471710291", false},    // Rameswaram Temple ← Temple police station
	{"tngis:police_stations:502", "osm:node/7199661754", false},    // Rameswaram Town ← Temple Police Station
	{"tngis:police_stations:1110", "osm:node/6859575314", false},   // Alagappuram ← Alagappapuram Police Station
	{"tngis:police_stations:1081", "osm:node/6859609827", false},   // Karaikudi North ← North Police Station, Karaikkudi
	{"tngis:police_stations:1087", "osm:way/815415916", false},     // Nachiyapuram ← நாச்சியார்புரம் காவல் நிலையம்
	{"tngis:police_stations:218", "osm:node/7880514352", false},    // V.K. Pudur ← Police Station, Veerakeralampudur
	{"tngis:police_stations:383", "osm:node/2153276888", false},    // Kumbakonam Taluk ← Taluk Police Station Kumbakonam
	{"tngis:police_stations:415", "osm:node/7216689413", false},    // Kumbakonam West ← West Police Station, Kumbakonam
	{"tngis:police_stations:416", "osm:node/5232302356", false},    // Tan West ← Police Station, Thanjavur
	{"osm:node/1988390146", "osm:node/5893838815", false},          // Adirampattinam ← G3
	{"tngis:police_stations:350", "osm:node/11816646131", false},   // Devathanapatty ← Police Station, Devadanapatti
	{"tngis:police_stations:365", "osm:node/11816672233", false},   // Periyakulam ← Police Station, Periyakulam
	{"tngis:police_stations:574", "osm:way/24385984", false},       // Town West ← G1
	{"tngis:police_stations:575", "osm:node/7067369294", false},    // Ketti PS ← Ketti Village Police Station
	{"tngis:police_stations:588", "osm:way/1425843725", false},     // Pudumand ← Pudumund Police Station
	{"tngis:police_stations:292", "osm:node/12705216101", false},   // Muthupettai ← Muthupet Police Station
	{"tngis:police_stations:279", "osm:node/13910328978", false},   // Tuk South ← B3 South Police Station
	{"tngis:police_stations:261", "osm:node/9743027919", false},    // Pudhukottai ← புதுக்கோட்டை காவல் நிலையம்
	{"tngis:police_stations:155", "osm:node/2156885345", false},    // Vettavalam ← Police Station, Vettavalam
	{"tngis:police_stations:66", "osm:way/1337331156", false},      // Vellore North ← Ideal North Police Station
	{"tngis:police_stations:68", "osm:node/4693434975", false},     // Viruthampet ← Viruthampattu police station
	{"tngis:police_stations:1021", "osm:way/1029921184", false},    // Viluppuram Taluk ← B4 Taluk Police Station
	{"tngis:police_stations:999", "osm:node/2039963456", false},    // Kedar ← J2 Police Station Kedar Jurisdiction
	{"tngis:police_stations:986", "osm:node/10949254831", false},   // Auruvile ← F2 Auroville Police Station
	{"tngis:police_stations:994", "osm:node/2578986788", false},    // Gingee ← Police Station, Gingee
	{"tngis:police_stations:976", "osm:node/3983676959", false},    // Viluppuram West ← Police Station, Villupuram
	{"tngis:police_stations:977", "osm:node/3983763747", false},    // Viluppuram Town ← Police Station, Villupuram
	{"tngis:police_stations:1039", "osm:node/4446339678", false},   // Kariyapatti ← Karipatti Police Station
	{"tngis:police_stations:1051", "osm:node/8541101418", false},   // Narikudi ← Narikudi, Virudhunagar
	{"tngis:police_stations:1070", "osm:node/4546946582", false},   // Virudhunagar West ← West Police Station, Virudhunagar
}
