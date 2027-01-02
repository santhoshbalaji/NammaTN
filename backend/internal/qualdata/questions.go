package qualdata

import (
	bd "nammatn/backend/internal/benefitdata"
)

func opt(value string, name bd.Text, field string, gives []string) bd.Option {
	o := bd.Option{Value: value, Label: name, Gives: gives}
	for i := range fields {
		if fields[i].Key == field {
			o.Group = &fields[i].Name
		}
	}
	return o
}

func when(q string, any ...string) *bd.When { return &bd.When{Q: q, Any: any} }

func ptr(x bd.Text) *bd.Text { return &x }

// Studies are the questions about what someone studied. The answers stay in
// the browser, like all others.
func Studies() []bd.Question {
	ug := bd.Question{Key: QUG, Type: "many", When: when(QPassed, "degree", "pg", "phd"),
		Label: t("What was your first degree in?", "உங்கள் இளநிலைப் பட்டம் எந்தப் பாடத்தில்?"),
		Help:  ptr(t("Choose all your first degrees.", "உங்கள் இளநிலைப் பட்டங்கள் அனைத்தையும் தேர்ந்தெடுங்கள்."))}
	pg := bd.Question{Key: QPG, Type: "many", When: when(QPassed, "pg", "phd"),
		Label: t("What was your postgraduate degree in?", "உங்கள் முதுநிலைப் பட்டம் எந்தப் பாடத்தில்?"),
		Help:  ptr(t("Choose all your postgraduate degrees.", "உங்கள் முதுநிலைப் பட்டங்கள் அனைத்தையும் தேர்ந்தெடுங்கள்."))}
	phd := bd.Question{Key: QPhD, Type: "many", When: when(QPassed, "phd"),
		Label: t("What is your Ph.D. in?", "உங்கள் முனைவர் பட்டம் (Ph.D.) எந்தப் பாடத்தில்?"),
		Help:  ptr(t("Choose the nearest subject.", "மிக நெருக்கமான பாடத்தைத் தேர்ந்தெடுங்கள்."))}
	for _, s := range subjects {
		if s.UG {
			ug.Options = append(ug.Options, opt(s.Code, s.Name, s.Field, s.Gives))
		}
		if s.PG {
			pg.Options = append(pg.Options, opt(s.Code, s.Name, s.Field, s.Gives))
			phd.Options = append(phd.Options, opt(s.Code, s.Name, s.Field, nil))
		}
	}
	sp := bd.Question{Key: QSpeciality, Type: "many", When: when(QUG, "mbbs"),
		Label: t("What is your medical speciality?", "உங்கள் மருத்துவச் சிறப்புத் துறை எது?"),
		Help:  ptr(t("That of your MD, MS, DNB, DM, M.Ch. or diploma.", "உங்கள் MD, MS, DNB, DM, M.Ch. அல்லது டிப்ளோமாவின் துறை."))}
	for _, s := range specialities {
		sp.Options = append(sp.Options, bd.Option{Value: s.Code, Label: s.Name})
	}
	sp.Options = append(sp.Options, bd.Option{Value: bd.None, Label: t("None, I have MBBS only", "எதுவும் இல்லை, MBBS மட்டும்")})
	tr := bd.Question{Key: QTraining, Type: "many",
		Label: t("Do you have any of these courses, certificates or licences?", "இந்தப் படிப்பு, சான்றிதழ், உரிமங்களில் எது உங்களிடம் உள்ளது?"),
		Help:  ptr(t("Choose all that apply.", "பொருந்துபவை அனைத்தையும் தேர்ந்தெடுக்கவும்."))}
	for _, c := range courses {
		tr.Options = append(tr.Options, opt(c.Code, c.Name, c.Field, nil))
	}
	tr.Options = append(tr.Options, bd.Option{Value: bd.None, Label: t("None of these", "எதுவும் இல்லை")})
	return []bd.Question{bd.Passed(), ug, pg, phd, sp, tr}
}

// Years asks for working experience; the answer is the least number of years.
func Years() bd.Question {
	o := func(v, en, ta string) bd.Option { return bd.Option{Value: v, Label: t(en, ta)} }
	return bd.Question{Key: QYears, Type: "one",
		Label: t("How many years have you worked in your field?", "உங்கள் துறையில் எத்தனை ஆண்டுகள் வேலை செய்துள்ளீர்கள்?"),
		Options: []bd.Option{
			o("0", "Less than a year, or not yet", "ஓராண்டுக்கும் குறைவு, அல்லது இன்னும் இல்லை"),
			o("1", "1 year", "1 ஆண்டு"), o("2", "2 years", "2 ஆண்டுகள்"), o("3", "3 or 4 years", "3 அல்லது 4 ஆண்டுகள்"),
			o("5", "5 or 6 years", "5 அல்லது 6 ஆண்டுகள்"), o("7", "7 to 9 years", "7 முதல் 9 ஆண்டுகள்"), o("10", "10 years or more", "10 ஆண்டுகள் அல்லது அதற்கு மேல்"),
		}}
}
