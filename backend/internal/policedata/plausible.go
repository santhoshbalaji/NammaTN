package policedata

import (
	"regexp"
	"strings"
)

// The official citizen-portal grid (police.tn.gov.in) sometimes records a
// station officer's designation as a state-level rank: e.g. the Inspector of
// AWPS Thiruthuraipoondi listed as "INSPECTOR GENERAL OF POLICE". Shown as-is,
// those station inspectors surfaced as "State leadership". PlausibleDesignation
// corrects a senior designation (DGP/ADGP/IGP/DIG) that is attached to a
// station-level posting, keeping genuine senior offices untouched.

// postingRankPrefix: a posting that names its own rank ("SP FPB", "DCP HIGH
// COURT SECURITY", "ADSP FPB") states the real rank of the post.
var postingRankPrefix = []struct{ prefix, designation string }{
	{"ADDL SP", "ADDITIONAL SUPERINTENDENT OF POLICE"},
	{"ADDL. SP", "ADDITIONAL SUPERINTENDENT OF POLICE"},
	{"ADSP", "ADDITIONAL SUPERINTENDENT OF POLICE"},
	{"ADDL DCP", "ADDITIONAL DEPUTY COMMISSIONER OF POLICE"},
	{"ADCP", "ADDITIONAL DEPUTY COMMISSIONER OF POLICE"},
	{"DCP", "DEPUTY COMMISSIONER OF POLICE"},
	{"ACP", "ASSISTANT COMMISSIONER OF POLICE"},
	{"DSP", "DEPUTY SUPERINTENDENT OF POLICE"},
	{"SP", "SUPERINTENDENT OF POLICE"},
}

// seniorOffice matches postings that are genuinely senior offices: the
// commissioner's own office ("COIMBATORE CITY"), Addl/Joint CP offices,
// zones, ranges, headquarters and directorates.
var seniorOffice = regexp.MustCompile(`\b(COP|JCOP|ADGP|IGP|DIG|DGP|JC|COMMISSIONER|ZONE|RANGE|HQ|HQRS|HEADQUARTERS?|DIRECTOR(ATE)?)\b|\bCITY$`)

// PlausibleDesignation returns the designation to show for an officer and
// whether it was corrected. Only senior ranks (DGP/ADGP/IGP/DIG) written out in
// full are checked: that is how the old grid recorded them. Abbreviated posts
// ("IGP Crime") come from the curated Contact Us pages.
func PlausibleDesignation(designation, posting string) (string, bool) {
	if _, short := shortRank(designation); short || RankOrder(designation) > 4 {
		return designation, false
	}
	p := strings.ToUpper(strings.Join(strings.Fields(posting), " "))
	if p == "" {
		return designation, false // no posting to judge by
	}
	for _, r := range postingRankPrefix {
		if p == r.prefix || strings.HasPrefix(p, r.prefix+" ") || strings.HasPrefix(p, r.prefix+"-") {
			return r.designation, true
		}
	}
	if seniorOffice.MatchString(p) {
		return designation, false
	}
	// A station, outpost, AWPS, traffic or intelligence section: an Inspector post.
	return "INSPECTOR OF POLICE", true
}
