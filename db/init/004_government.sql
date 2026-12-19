CREATE TABLE IF NOT EXISTS government_officials (
  id           SERIAL PRIMARY KEY,
  name         TEXT        NOT NULL,
  name_local   TEXT,
  position     TEXT        NOT NULL,
  ministry     TEXT        NOT NULL DEFAULT '',
  party        TEXT        NOT NULL DEFAULT '',
  constituency TEXT        NOT NULL DEFAULT '',
  photo_url    TEXT,
  phone        TEXT,
  email        TEXT,
  sort_order   INTEGER     NOT NULL DEFAULT 0,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT uq_govt_official_name UNIQUE (name)
);

CREATE INDEX IF NOT EXISTS idx_govt_officials_position  ON government_officials (position);
CREATE INDEX IF NOT EXISTS idx_govt_officials_sort_id   ON government_officials (sort_order, id);

-- Current Government of Tamil Nadu (Council of Ministers sworn in 10-22 May 2026, TVK-led).
-- This is the initial seed for a fresh database; the Government page's "Sync from Wikipedia"
-- button refreshes it live from https://en.wikipedia.org/wiki/Tamil_Nadu_Council_of_Ministers.
INSERT INTO government_officials (name, position, ministry, party, constituency, sort_order) VALUES
('C. Joseph Vijay', 'Chief Minister', 'Public, General Administration, Indian Administrative Service, Indian Police Service, Indian Forest Service, District Revenue Officers, Police, Home, Special Programme Implementation, Special Initiatives, Poverty Alleviation Programme and Rural Indebtedness, Youth Welfare, Welfare of Children, Aged and Differently Abled Persons, Municipal Administration, Urban and Water Supply', 'TVK', 'Perambur', 1),
('N. Anand', 'Cabinet Minister', 'Rural Development, Panchayats and Panchayat Union, Irrigation Projects including Small Irrigation', 'TVK', 'Thiyagarayanagar', 10),
('Aadhav Arjuna', 'Cabinet Minister', 'Public Works (Buildings), Highways and Minor Ports, Sports Development', 'TVK', 'Villivakkam', 11),
('K. G. Arunraj', 'Cabinet Minister', 'Health, Medical Education and Family Welfare', 'TVK', 'Tiruchengode', 12),
('K. A. Sengottaiyan', 'Cabinet Minister', 'Revenue, District Revenue Establishment, Deputy Collectors, Disaster Management, Boodhan, Gramadhan, Legislative Assembly', 'TVK', 'Gobichettipalayam', 13),
('P. Venkataramanan', 'Cabinet Minister', 'Food and Civil Supplies, Consumer Protection and Price Control', 'TVK', 'Mylapore', 14),
('C. T. R. Nirmal Kumar', 'Cabinet Minister', 'Electricity, Non-Conventional Energy Development, Law, Courts, Prisons, Prevention of Corruption, Governor and Ministry, Elections, Passports', 'TVK', 'Thiruparankundram', 15),
('Rajmohan Arumugam', 'Cabinet Minister', 'School Education, Archaeology, Tamil Official Language and Tamil Culture, Information & Publicity, Film Technology and Cinematograph Act, Newsprint Control, Stationery and Printing, Government Press', 'TVK', 'Egmore', 16),
('T. K. Prabhu', 'Cabinet Minister', 'Minerals and Mines', 'TVK', 'Karaikudi', 17),
('S. Keerthana', 'Cabinet Minister', 'Industries, Investment Promotion', 'TVK', 'Sivakasi', 18),
('Srinath', 'Cabinet Minister', 'Fisheries, Fisheries Development Corporation', 'TVK', 'Thoothukkudi', 19),
('Kamali. S.', 'Cabinet Minister', 'Animal Husbandry', 'TVK', 'Avanashi (SC)', 20),
('C. Vijayalakshmi', 'Cabinet Minister', 'Milk and Dairy Development', 'TVK', 'Kumarapalayam', 21),
('R. V. Ranjithkumar', 'Cabinet Minister', 'Forest', 'TVK', 'Kancheepuram', 22),
('Vinoth', 'Cabinet Minister', 'Agriculture, Agriculture Engineering, Agro Service Co-operatives, Horticulture, Sugar, Sugarcane Excise, Sugarcane Development, Waste Land Development', 'TVK', 'Kumbakonam', 23),
('Rajeev', 'Cabinet Minister', 'Environment, Pollution Control Board, Climate Change', 'TVK', 'Tiruvadanai', 24),
('B. Rajkumar', 'Cabinet Minister', 'House, Rural Housing, Town Planning Projects, Housing Development, Accommodation Control, CMDA, Tamil Nadu Urban Habitat Development Board, Urban Development', 'TVK', 'Cuddalore', 25),
('V. Gandhiraj', 'Cabinet Minister', 'Co-operation', 'TVK', 'Arakkonam (SC)', 26),
('P. Mathanraja', 'Cabinet Minister', 'Rural Industries including, Cottage Industries, Small Industries', 'TVK', 'Ottapidaram (SC)', 27),
('Jegadeshwari. K.', 'Cabinet Minister', 'Social Welfare including, Women Welfare, Orphanages and, Correctional Administration and, Beggar Homes and, Social Reforms &, Nutritious Meal Programme', 'TVK', 'Rajapalayam', 28),
('M. Vijay Balaji', 'Cabinet Minister', 'Handlooms and Textiles, Khadi and, Village Industries Board', 'TVK', 'Erode East', 29),
('Logesh Tamilselvan', 'Cabinet Minister', 'Commercial Taxes, Registration and Stamp Act, Debt Relief including legislation on Money lending, Chits and Registration of Companies', 'TVK', 'Rasipuram (SC)', 30),
('Vijay Tamilan Parthiban', 'Cabinet Minister', 'Motor Vehicle Acts - Administration Transport, Nationalised Transport, Motor Vehicles Act', 'TVK', 'Salem South', 31),
('S. Ramesh', 'Cabinet Minister', 'Hindu Religious and Charitable Endowments', 'TVK', 'Srirangam', 32),
('R. Kumar', 'Cabinet Minister', 'Artificial Intelligence, Information Technology and Digital Services', 'TVK', 'Velachery', 33),
('Thennarasu. K.', 'Cabinet Minister', 'Non-Resident Tamils Welfare, Refugees & evacuees', 'TVK', 'Sriperumbudur', 34),
('V. Sampath Kumar', 'Cabinet Minister', 'Backward Classes Welfare, Most Backward Classes Welfare, De-notified Communities Welfare', 'TVK', 'Coimbatore North', 35),
('J. Mohamed Farvas', 'Cabinet Minister', 'Labour Welfare, Population, Employment and Training, Census, Weights and Measures, Urban and Rural Employment and, Bonded Labour Welfare', 'TVK', 'Arantangi', 36),
('D. Sarathkumar', 'Cabinet Minister', 'Human Resources Management, Ex-Servicemen Welfare', 'TVK', 'Tambaram', 37),
('N. Marie Wilson', 'Cabinet Minister', 'Finance, Pensions and Pensionary Benefits, Planning & Development', 'TVK', 'R. K. Nagar', 38),
('K. Vignesh', 'Cabinet Minister', 'Prohibition and Excise', 'TVK', 'Kinathukadavu', 39),
('S. Rajeshkumar', 'Cabinet Minister', 'Tourism, Tourism Development Corporation', 'INC', 'Killiyoor', 40),
('P. Viswanathan', 'Cabinet Minister', 'Higher Education including, Technical Education, Electronics, Science and Technology', 'TVK', 'Melur', 41),
('A. M. Shahjahan', 'Cabinet Minister', 'Minorities Welfare, Wakf Board', 'IUML', 'Papanasam', 42),
('Vanni Arasu', 'Cabinet Minister', 'Adi Dravidar Welfare, Hill Tribes', 'VCK', 'Tindivanam', 43)
ON CONFLICT (name) DO NOTHING;

-- government_officials.ac_id (FK → assembly_constituencies, which is created later in 012)
-- is added at boot by Go government.EnsureSchema, once every base table exists. It must NOT
-- be added here: this file runs before 012 on a fresh volume, so the FK would reference a
-- not-yet-created table and abort db/init. See backend/internal/store/government.go.
