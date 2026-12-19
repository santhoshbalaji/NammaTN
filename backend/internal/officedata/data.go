// Package officedata holds the curated seed dataset of Government of Tamil Nadu
// office locations for the revenue-administration hierarchy.
//
// Data provenance:
//   - District Collectorate addresses and PIN codes were collected from each
//     district's official NIC site (https://<district>.nic.in) "Contact Us" page
//     (see each row's Source). All 38 districts are covered. Phone numbers and
//     email addresses are deliberately NOT stored: the app links to the Source
//     page so citizens always see the office's current contact details.
//   - Department headquarters (Heads of Department) are the state-level offices in
//     Chennai, sourced from tn.gov.in / departmental sites (see Source).
//   - Coordinates are best-effort decimal degrees for the office building / district
//     HQ town centre — accurate enough to place a marker, not survey-grade.
//
// Taluk (Tahsildar) offices are NOT listed here: one is generated per taluk at seed
// time, located at the taluk headquarters town. VAO offices are likewise not listed:
// a VAO's office is its revenue village, already enumerated in the `villages` table.
package officedata

// Office levels stored in the offices table.
const (
	LevelCollectorate = "collectorate"
	LevelDepartment   = "department"
	LevelTaluk        = "taluk"
)

// Office is one curated government office location.
type Office struct {
	Level          string
	District       string // district name, matched to districts.id at seed time
	Name           string
	Designation    string
	DepartmentSlug string // optional link to a departments.slug
	Address        string
	City           string
	Pincode        string
	Latitude       float64
	Longitude      float64
	Website        string
	Source         string
}

// All returns the full curated dataset (collectorates + department HQs).
func All() []Office {
	out := make([]Office, 0, len(collectorates)+len(departments))
	out = append(out, collectorates...)
	out = append(out, departments...)
	return out
}

// collectorates is the District Collectorate (Collector's office) for all 38 districts.
var collectorates = []Office{
	{Level: LevelCollectorate, District: "Chennai", Name: "Chennai District Collectorate", Designation: "District Collector", Address: "Fourth Floor, M. Singaravelar Maaligai, 62, Rajaji Salai", City: "Chennai", Pincode: "600001", Latitude: 13.0900, Longitude: 80.2890, Website: "https://chennai.nic.in", Source: "https://chennai.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tiruvallur", Name: "Tiruvallur District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Tiruvallur", City: "Tiruvallur", Pincode: "602001", Latitude: 13.1417, Longitude: 79.8929, Website: "https://tiruvallur.nic.in", Source: "https://tiruvallur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Kancheepuram", Name: "Kancheepuram District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Kancheepuram", City: "Kancheepuram", Pincode: "631501", Latitude: 12.8269, Longitude: 79.6857, Website: "https://kancheepuram.nic.in", Source: "https://kancheepuram.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Chengalpattu", Name: "Chengalpattu District Collectorate", Designation: "District Collector", Address: "Collectorate, GST Road, Chengalpattu", City: "Chengalpattu", Pincode: "603001", Latitude: 12.6920, Longitude: 79.9760, Website: "https://chengalpattu.nic.in", Source: "https://chengalpattu.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Ranipet", Name: "Ranipet District Collectorate", Designation: "District Collector", Address: "Collectorate, M.B.T Road, Bharathi Nagar, Ranipet", City: "Ranipet", Pincode: "632403", Latitude: 12.9321, Longitude: 79.3335, Website: "https://ranipet.nic.in", Source: "https://ranipet.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Vellore", Name: "Vellore District Collectorate", Designation: "District Collector", Address: "A Block, 2nd Floor, Collectorate, Sathuvachari, Vellore", City: "Vellore", Pincode: "632009", Latitude: 12.9434, Longitude: 79.1653, Website: "https://vellore.nic.in", Source: "https://vellore.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tirupathur", Name: "Tirupathur District Collectorate", Designation: "District Collector", Address: "Collectorate, Government Garden, Tirupathur", City: "Tirupathur", Pincode: "635601", Latitude: 12.4984, Longitude: 78.5602, Website: "https://tirupathur.nic.in", Source: "https://tirupathur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tiruvannamalai", Name: "Tiruvannamalai District Collectorate", Designation: "District Collector", Address: "Collectorate, Vengikkal, Tiruvannamalai", City: "Tiruvannamalai", Pincode: "606604", Latitude: 12.2699, Longitude: 79.0704, Website: "https://tiruvannamalai.nic.in", Source: "https://tiruvannamalai.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Villupuram", Name: "Viluppuram District Collectorate", Designation: "District Collector", Address: "Master Plan Complex, Collectorate, Moovendar Nagar, Viluppuram", City: "Villupuram", Pincode: "605602", Latitude: 11.9318, Longitude: 79.4805, Website: "https://viluppuram.nic.in", Source: "https://viluppuram.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Kallakurichi", Name: "Kallakurichi District Collectorate", Designation: "District Collector", Address: "Collectorate, Kallakurichi", City: "Kallakurichi", Pincode: "606202", Latitude: 11.7387, Longitude: 78.9609, Website: "https://kallakurichi.nic.in", Source: "https://kallakurichi.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Cuddalore", Name: "Cuddalore District Collectorate", Designation: "District Collector", Address: "First Floor, New Collectorate Building, Manjakuppam", City: "Cuddalore", Pincode: "607001", Latitude: 11.7480, Longitude: 79.7680, Website: "https://cuddalore.nic.in", Source: "https://cuddalore.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Salem", Name: "Salem District Collectorate", Designation: "District Collector", Address: "Room No. 101, First Floor, Collectorate", City: "Salem", Pincode: "636001", Latitude: 11.6643, Longitude: 78.1460, Website: "https://salem.nic.in", Source: "https://salem.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Namakkal", Name: "Namakkal District Collectorate", Designation: "District Collector", Address: "1st Floor, Main Building, District Collectorate, Tiruchengode Road", City: "Namakkal", Pincode: "637003", Latitude: 11.2240, Longitude: 78.1650, Website: "https://namakkal.nic.in", Source: "https://namakkal.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Dharmapuri", Name: "Dharmapuri District Collectorate", Designation: "District Collector", Address: "Room No. 201, 1st Floor, Collectorate New Building", City: "Dharmapuri", Pincode: "636705", Latitude: 12.1210, Longitude: 78.1580, Website: "https://dharmapuri.nic.in", Source: "https://dharmapuri.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Krishnagiri", Name: "Krishnagiri District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate", City: "Krishnagiri", Pincode: "635115", Latitude: 12.5270, Longitude: 78.2140, Website: "https://krishnagiri.nic.in", Source: "https://krishnagiri.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Erode", Name: "Erode District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate", City: "Erode", Pincode: "638011", Latitude: 11.3410, Longitude: 77.7170, Website: "https://erode.nic.in", Source: "https://erode.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Coimbatore", Name: "Coimbatore District Collectorate", Designation: "District Collector", Address: "Collectorate Building, State Bank Road, Gopalapuram", City: "Coimbatore", Pincode: "641018", Latitude: 10.9990, Longitude: 76.9680, Website: "https://coimbatore.nic.in", Source: "https://coimbatore.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tiruppur", Name: "Tiruppur District Collectorate", Designation: "District Collector", Address: "Collectorate, Cotton Market Building, Palladam Road", City: "Tiruppur", Pincode: "641604", Latitude: 11.1050, Longitude: 77.3410, Website: "https://tiruppur.nic.in", Source: "https://tiruppur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Nilgiris", Name: "Nilgiris District Collectorate", Designation: "District Collector", Address: "Collectorate, Near Charing Cross, Udhagamandalam", City: "Udhagamandalam", Pincode: "643001", Latitude: 11.4120, Longitude: 76.7000, Website: "https://nilgiris.nic.in", Source: "https://nilgiris.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Karur", Name: "Karur District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Thanthondrimalai", City: "Karur", Pincode: "639007", Latitude: 10.9670, Longitude: 78.0670, Website: "https://karur.nic.in", Source: "https://karur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tiruchirappalli", Name: "Tiruchirappalli District Collectorate", Designation: "District Collector", Address: "District Collector Office, Collectorate, Tiruchirappalli", City: "Tiruchirappalli", Pincode: "620001", Latitude: 10.8230, Longitude: 78.6850, Website: "https://tiruchirappalli.nic.in", Source: "https://tiruchirappalli.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Perambalur", Name: "Perambalur District Collectorate", Designation: "District Collector", Address: "District Collectorate, Perambalur", City: "Perambalur", Pincode: "621212", Latitude: 11.2330, Longitude: 78.8750, Website: "https://perambalur.nic.in", Source: "https://perambalur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Ariyalur", Name: "Ariyalur District Collectorate", Designation: "District Collector", Address: "District Collectorate, Jayankondam Road, Ariyalur", City: "Ariyalur", Pincode: "621704", Latitude: 11.1380, Longitude: 79.0780, Website: "https://ariyalur.nic.in", Source: "https://ariyalur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Thanjavur", Name: "Thanjavur District Collectorate", Designation: "District Collector", Address: "The District Collector, Collectorate, Thanjavur", City: "Thanjavur", Pincode: "613010", Latitude: 10.7830, Longitude: 79.1370, Website: "https://thanjavur.nic.in", Source: "https://thanjavur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tiruvarur", Name: "Tiruvarur District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Thiruvarur", City: "Tiruvarur", Pincode: "610004", Latitude: 10.7730, Longitude: 79.6360, Website: "https://tiruvarur.nic.in", Source: "https://tiruvarur.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Nagapattinam", Name: "Nagapattinam District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Nagapattinam", City: "Nagapattinam", Pincode: "611001", Latitude: 10.7660, Longitude: 79.8420, Website: "https://nagapattinam.nic.in", Source: "https://nagapattinam.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Mayiladuthurai", Name: "Mayiladuthurai District Collectorate", Designation: "District Collector", Address: "District Collectorate, Mayiladuthurai", City: "Mayiladuthurai", Pincode: "609305", Latitude: 11.1030, Longitude: 79.6550, Website: "https://mayiladuthurai.nic.in", Source: "https://mayiladuthurai.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Pudukkottai", Name: "Pudukkottai District Collectorate", Designation: "District Collector", Address: "Second Floor, Collectorate, Pudukkottai", City: "Pudukkottai", Pincode: "622005", Latitude: 10.3790, Longitude: 78.8210, Website: "https://pudukkottai.nic.in", Source: "https://pudukkottai.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Sivaganga", Name: "Sivaganga District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Sivaganga", City: "Sivaganga", Pincode: "630562", Latitude: 9.8470, Longitude: 78.4830, Website: "https://sivaganga.nic.in", Source: "https://sivaganga.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Ramanathapuram", Name: "Ramanathapuram District Collectorate", Designation: "District Collector", Address: "District Collector Office, Collectorate, Ramanathapuram", City: "Ramanathapuram", Pincode: "623503", Latitude: 9.3710, Longitude: 78.8350, Website: "https://ramanathapuram.nic.in", Source: "https://ramanathapuram.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Madurai", Name: "Madurai District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Madurai", City: "Madurai", Pincode: "625020", Latitude: 9.9252, Longitude: 78.1198, Website: "https://madurai.nic.in", Source: "https://madurai.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Theni", Name: "Theni District Collectorate", Designation: "District Collector", Address: "The District Collector, Collectorate, Theni", City: "Theni", Pincode: "625531", Latitude: 10.0104, Longitude: 77.4768, Website: "https://theni.nic.in", Source: "https://theni.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Dindigul", Name: "Dindigul District Collectorate", Designation: "District Collector", Address: "First Floor, Collectorate, Dindigul", City: "Dindigul", Pincode: "624004", Latitude: 10.3624, Longitude: 77.9695, Website: "https://dindigul.nic.in", Source: "https://dindigul.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Virudhunagar", Name: "Virudhunagar District Collectorate", Designation: "District Collector", Address: "New Collectorate, Sattur Road, Virudhunagar", City: "Virudhunagar", Pincode: "626002", Latitude: 9.5851, Longitude: 77.9624, Website: "https://virudhunagar.nic.in", Source: "https://virudhunagar.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tenkasi", Name: "Tenkasi District Collectorate", Designation: "District Collector", Address: "The District Collector, Collectorate, Tenkasi", City: "Tenkasi", Pincode: "627811", Latitude: 8.9591, Longitude: 77.3152, Website: "https://tenkasi.nic.in", Source: "https://tenkasi.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Tirunelveli", Name: "Tirunelveli District Collectorate", Designation: "District Collector", Address: "The District Collector, Collectorate, Kokkirakulam, Tirunelveli", City: "Tirunelveli", Pincode: "627009", Latitude: 8.7296, Longitude: 77.7089, Website: "https://tirunelveli.nic.in", Source: "https://tirunelveli.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Thoothukudi", Name: "Thoothukudi District Collectorate", Designation: "District Collector", Address: "The District Collector, First Floor, Collector Office, Thoothukudi", City: "Thoothukudi", Pincode: "628101", Latitude: 8.8005, Longitude: 78.1485, Website: "https://thoothukudi.nic.in", Source: "https://thoothukudi.nic.in/contact-us/"},
	{Level: LevelCollectorate, District: "Kanyakumari", Name: "Kanniyakumari District Collectorate", Designation: "District Collector", Address: "The District Collector, Collectorate, Nagercoil", City: "Nagercoil", Pincode: "629001", Latitude: 8.1833, Longitude: 77.4119, Website: "https://kanniyakumari.nic.in", Source: "https://kanniyakumari.nic.in/contact-us/"},
}

// departments is the state-level Head-of-Department headquarters (all in Chennai).
var departments = []Office{
	{Level: LevelDepartment, District: "Chennai", Name: "Secretariat, Fort St. George", Designation: "Government Secretariat", Address: "Secretariat, Fort St. George, Chennai", City: "Chennai", Pincode: "600009", Latitude: 13.0797, Longitude: 80.2873, Website: "https://www.tn.gov.in", Source: "https://www.tn.gov.in/"},
	{Level: LevelDepartment, District: "Chennai", Name: "Commissionerate of Revenue Administration", Designation: "Head of Department", Address: "Ezhilagam, Kamarajar Salai, Chepauk, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0631, Longitude: 80.2820, Website: "https://www.cra.tn.gov.in", Source: "https://www.cra.tn.gov.in/contact.php"},
	{Level: LevelDepartment, District: "Chennai", Name: "Directorate of Public Health & Preventive Medicine", Designation: "Head of Department", Address: "359, Anna Salai, DMS Complex, Teynampet, Chennai", City: "Chennai", Pincode: "600006", Latitude: 13.0403, Longitude: 80.2493, Source: "https://www.tn.gov.in/detail_contact/1887/4"},
	{Level: LevelDepartment, District: "Chennai", Name: "Director General of Police (TN Police HQ)", Designation: "Head of Department", Address: "Office of the DGP, Dr. Radhakrishnan Salai, Mylapore, Chennai", City: "Chennai", Pincode: "600004", Latitude: 13.0570, Longitude: 80.2790, Source: "https://www.tn.gov.in/detail_contact/6946/4"},
	{Level: LevelDepartment, District: "Chennai", Name: "Directorate of School Education", Designation: "Head of Department", Address: "DPI Campus, College Road, Nungambakkam, Chennai", City: "Chennai", Pincode: "600006", Latitude: 13.0640, Longitude: 80.2470, Source: "https://www.dge.tn.gov.in/contact.html"},
	{Level: LevelDepartment, District: "Chennai", Name: "Directorate of Medical Education & Research", Designation: "Head of Department", Address: "162, Periyar E.V.R. High Road, Kilpauk, Chennai", City: "Chennai", Pincode: "600010", Latitude: 13.0790, Longitude: 80.2430, Source: "https://tnhealth.tn.gov.in/tngovin/dme/dme.php"},
	{Level: LevelDepartment, District: "Chennai", Name: "Commissionerate of Town Panchayats", Designation: "Head of Department", Address: "Urban Administrative Office Campus, Chennai", City: "Chennai", Pincode: "600028", Latitude: 13.0320, Longitude: 80.2500, Source: "https://dtp.tn.gov.in/project/reports/Public/ContactUs.php"},
	{Level: LevelDepartment, District: "Chennai", Name: "Commissioner of Municipal Administration", Designation: "Head of Department", Address: "Ezhilagam Annex, 6th Floor, Chepauk, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0631, Longitude: 80.2820, Source: "https://www.tn.gov.in/detail_contact/1853/4"},
	{Level: LevelDepartment, District: "Chennai", Name: "Directorate of Rural Development & Panchayat Raj", Designation: "Head of Department", Address: "Panagal Building, 4th & 5th Floor, Jeenis Road, Saidapet, Chennai", City: "Chennai", Pincode: "600015", Latitude: 13.0220, Longitude: 80.2250, Source: "https://www.tn.gov.in/detail_contact/1838/4"},
	{Level: LevelDepartment, District: "Chennai", Name: "Public Works Department (PWD)", Designation: "Head of Department", Address: "PWD Building, Kamarajar Salai, Chepauk, Triplicane, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0644, Longitude: 80.2828, Source: "https://en.wikipedia.org/wiki/Tamil_Nadu_Public_Works_Department"},
	{Level: LevelDepartment, District: "Chennai", Name: "Directorate of Collegiate Education", Designation: "Head of Department", Address: "DPI Campus, College Road, Nungambakkam, Chennai", City: "Chennai", Pincode: "600006", Latitude: 13.0640, Longitude: 80.2470, Source: "https://www.tn.gov.in/detail_contact/81545/4"},
	{Level: LevelDepartment, District: "Chennai", Name: "Commissioner of Land Administration", Designation: "Head of Department", Address: "2nd Floor, Ezhilagam, Chepauk, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0631, Longitude: 80.2820, Website: "https://cla.tn.gov.in", Source: "https://cla.tn.gov.in/contact_us.html"},
	{Level: LevelDepartment, District: "Chennai", Name: "Commissioner of Land Reforms", Designation: "Head of Department", Address: "Ezhilagam, Chepauk, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0631, Longitude: 80.2820, Website: "https://www.landreforms.tn.gov.in", Source: "https://www.landreforms.tn.gov.in/ContactUs.html"},
	{Level: LevelDepartment, District: "Chennai", Name: "Directorate of Agriculture", Designation: "Head of Department", Address: "1, Wallaja Road, PWD Estate, Chepauk, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0625, Longitude: 80.2790, Website: "https://www.tnagrisnet.tn.gov.in", Source: "https://www.tnagrisnet.tn.gov.in/home/contact/en"},
	{Level: LevelDepartment, District: "Chennai", Name: "Transport Commissionerate", Designation: "Head of Department", Address: "2nd Floor, Ezhilagam, Walaja Road, Chepauk, Chennai", City: "Chennai", Pincode: "600005", Latitude: 13.0631, Longitude: 80.2820, Source: "https://www.tn.gov.in/detail_contact/1896/4"},
	{Level: LevelDepartment, District: "Chennai", Name: "Registration Department (IG of Registration)", Designation: "Head of Department", Address: "No. 100, Santhome High Road, Chennai", City: "Chennai", Pincode: "600028", Latitude: 13.0274, Longitude: 80.2757, Website: "https://tnreginet.gov.in", Source: "https://www.tn.gov.in/detail_contact/3932/4"},
}
