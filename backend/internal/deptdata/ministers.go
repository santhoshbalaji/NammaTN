package deptdata

// MinisterSeed is one Council-of-Ministers entry for the public government
// directory. It mirrors the row shape of the government_officials table.
type MinisterSeed struct {
	Name         string
	Position     string
	Ministry     string // free-text portfolio list
	Party        string
	Constituency string
	SortOrder    int
	AC           int // assembly-constituency number (for ac_id resolution + photo)
}

// Ministers returns the Council of Ministers checked against the official
// government directory on 13 October 2026. Names retain stable application
// spellings; portfolios, ministerial titles and ordering follow the source.
const MinistersCheckedOn = "2026-10-13"

func Ministers() []MinisterSeed { return ministers }

var ministers = []MinisterSeed{
	{"C. Joseph Vijay", "Chief Minister", "Public, General Administration, Indian Administrative Service, Indian Police Service, Indian Forest Service, District Revenue Officers, Police, Home, Special Programme Implementation, Special Initiatives, Poverty Alleviation and Rural Indebtedness, Youth Welfare, Welfare of Children, Aged, Differently Abled Persons, Municipal Administration, Urban and Water Supply", "TVK", "Perambur", 1, 12},
	{"N. Anand", "Minister for Rural Development and Water Resources", "Rural Development, Panchayats and Panchayat Union, Irrigation, Irrigation Projects including Small Irrigation", "TVK", "Thiyagarayanagar", 2, 24},
	{"Aadhav Arjuna", "Minister for Public Works and Sports Development", "Public Works (Buildings, Highways and Minor Ports), Sports Development", "TVK", "Villivakkam", 3, 14},
	{"K. G. Arunraj", "Minister for Health, Medical Education and Family Welfare", "Health, Medical Education and Family Welfare", "TVK", "Tiruchengode", 4, 96},
	{"K. A. Sengottaiyan", "Minister for Revenue and Disaster Management", "Revenue, District Revenue Establishment, Deputy Collectors, Disaster Management, Boodhan, Gramadhan and Legislative Assembly", "TVK", "Gobichettipalayam", 5, 106},
	{"P. Venkataramanan", "Minister for Food and Civil Supplies", "Food and Civil Supplies, Consumer Protection and Price Control", "TVK", "Mylapore", 6, 25},
	{"C. T. R. Nirmal Kumar", "Minister for Energy Resources and Law", "Electricity & Non-Conventional Energy Development, Law, Courts, Prisons and Prevention of Corruption, Governor, Elections and Passports", "TVK", "Thiruparankundram", 7, 195},
	{"Rajmohan Arumugam", "Minister for School Education, Tamil Development, Information and Publicity", "School Education, Archaeology, Tamil Official Language and Tamil Culture, Information & Publicity, Film Technology and Cinematograph Act, Newsprint Control, Stationery and Printing, Government Press", "TVK", "Egmore", 8, 16},
	{"T. K. Prabhu", "Minister for Natural Resources", "Minerals and Mines", "TVK", "Karaikudi", 9, 184},
	{"S. Keerthana", "Minister for Industries", "Industries, Investment Promotion", "TVK", "Sivakasi", 10, 205},
	{"P. Viswanathan", "Minister for Higher Education", "Higher Education including Technical Education, Electronics, Science and Technology", "INC", "Melur", 11, 188},
	{"S. Rajeshkumar", "Minister for Tourism", "Tourism and Tourism Development Corporation", "INC", "Killiyoor", 12, 234},
	{"A. M. Shahjahan", "Minister for Minorities Welfare", "Minorities Welfare and Wakf Board", "IUML", "Papanasam", 13, 172},
	{"Vanni Arasu", "Minister for Social Justice", "Adi Dravidar Welfare and Hill Tribes", "VCK", "Tindivanam", 14, 72},
	{"Vijay Tamilan Parthiban", "Minister for Transport", "Motor Vehicle Acts – Administration, Transport, Nationalised Transport and Motor Vehicles Act", "TVK", "Salem South", 15, 90},
	{"B. Rajkumar", "Minister for Housing and Urban Development", "Housing, Rural Housing, Town Planning Projects and Housing Development, Accommodation Control, CMDA, Tamil Nadu Urban Habitat Development Board, Urban Planning and Urban Development", "TVK", "Cuddalore", 16, 155},
	{"V. Sampath Kumar", "Minister for Backward Classes Welfare", "Backward Classes Welfare, Most Backward Classes Welfare and De-notified Communities Welfare", "TVK", "Coimbatore North", 17, 118},
	{"M. Vijay Balaji", "Minister for Handlooms, Textiles and Khadi", "Handlooms and Textiles, Khadi and Village Industries Board", "TVK", "Erode East", 18, 98},
	{"K. Vignesh", "Minister for Prohibition and Excise", "Prohibition and Excise", "TVK", "Kinathukadavu", 19, 122},
	{"K. Thennarasu", "Minister for Non-Resident Tamils Welfare", "Non-Resident Tamils Welfare, Refugees & evacuees", "TVK", "Sriperumbudur", 20, 29},
	{"J. Mohamed Farvas", "Minister for Labour Welfare and Skill Development", "Labour Welfare, Population, Employment and Training, Census, Weights and Measures, Urban and Rural Employment and Bonded Labour Welfare", "TVK", "Arantangi", 21, 183},
	{"V. Gandhiraj", "Minister for Co-operation", "Co-operation", "TVK", "Arakkonam (SC)", 22, 38},
	{"K. Jegadeshwari", "Minister for Social Welfare and Women Empowerment", "Social Welfare including Women Welfare, Orphanages and Correctional Administration and Beggar Homes and Social Reforms & Nutritious Meal Programme", "TVK", "Rajapalayam", 23, 202},
	{"Vinoth", "Minister for Agriculture - Farmers Welfare", "Agriculture, Agricultural Engineering, Agro Service Co-operatives, Horticulture, Sugar, Sugarcane Excise, Sugarcane Development and Waste Land Development", "TVK", "Kumbakonam", 24, 171},
	{"C. Vijayalakshmi", "Minister for Milk and Dairy Development", "Milk and Dairy Development", "TVK", "Kumarapalayam", 25, 97},
	{"D. Sarathkumar", "Minister for Human Resources Management", "Human Resources Management & Ex-Servicemen Welfare", "TVK", "Tambaram", 26, 31},
	{"S. Ramesh", "Minister for Hindu Religious and Charitable Endowments", "Hindu Religious and Charitable Endowments", "TVK", "Srirangam", 27, 139},
	{"P. Mathanraja", "Minister for Micro, Small and Medium Enterprises", "Rural Industries including Cottage Industries, Small Industries", "TVK", "Ottapidaram (SC)", 28, 217},
	{"N. Marie Wilson", "Minister for Finance, Planning and Development", "Finance, Pensions and Pensionary Benefits, Planning & Development", "TVK", "R. K. Nagar", 29, 11},
	{"Srinath", "Minister for Fisheries - Fishermen Welfare", "Fisheries, Fisheries Development Corporation", "TVK", "Thoothukkudi", 30, 214},
	{"S. Kamali", "Minister for Animal Husbandry", "Animal Husbandry", "TVK", "Avanashi (SC)", 31, 112},
	{"R. Kumar", "Minister for Artificial Intelligence, Information Technology and Digital Services", "Artificial Intelligence, Information Technology and Digital Services", "TVK", "Velachery", 32, 26},
	{"R. V. Ranjithkumar", "Minister for Forests", "Forests", "TVK", "Kancheepuram", 33, 37},
	{"Logesh Tamilselvan", "Minister for Commercial Taxes and Registration", "Commercial Taxes, Registration and Stamp Act, Debt Relief including legislation on Money lending, Chits and Registration of Companies", "TVK", "Rasipuram (SC)", 34, 92},
	{"Rajeev", "Minister for Environment and Climate Change", "Environment, Pollution Control Board, Climate Change", "TVK", "Tiruvadanai", 35, 210},
}
