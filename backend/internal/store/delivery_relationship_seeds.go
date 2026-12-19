package store

import "context"

const (
	deliveryReviewBy       = "NammaTN editorial review 2026-27"
	commitmentManifestoURL = "https://tvkvijay.com/en/manifesto"
)

// curatedDeliveryRelationshipSeeds contains only relationships supported by
// the wording of the records currently held in the three public registers.
// "related" means policy or delivery overlap, not proof that a commitment has
// been fulfilled. Financial values remain source values and are not additive.
var curatedDeliveryRelationshipSeeds = []DeliveryRecordRelationshipInput{
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-006",
		TargetType: "scheme", TargetID: "providing-laptops-to-college-students", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same target group and stated amount",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-006 and Citizen Budget scheme register",
		Note: "Both records describe free laptops for college students and state ₹2,000 crore. This is the same source value and must not be added across registers.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-026",
		TargetType: "scheme", TargetID: "subsidies-and-grants-for-public-distribution-system", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Same programme identity with different published figures",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-026 and Citizen Budget scheme register",
		Note: "Both records identify PDS food subsidy support, but the RBE announcement states ₹14,000 crore and the Citizen Budget scheme table states ₹14,019 crore. The values must remain separate pending line-item reconciliation.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-022",
		TargetType: "scheme", TargetID: "assistance-to-transport-undertakings", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Same public transport undertaking support",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-022 and Citizen Budget scheme register",
		Note: "Both records fund State Transport Undertakings. Their stated values differ (₹11,330 crore and ₹10,108 crore), so scope may differ and the amounts must not be combined.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "11",
		TargetType: "budget_announcement", TargetID: "A-003", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Same residential Kamarajar school concept",
		SourceURL: rbeSpeechURL, SourceReference: "Manifesto commitment 11 compared with RBE 2026-27 announcement A-003",
		Note: "Both records concern residential Kamarajar schools. The announcement does not state the commitment's 100-school count, so this link is not evidence that the commitment has been fulfilled.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "1",
		TargetType: "scheme", TargetID: "magalir-urimai-thittam", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Same women-head-of-household beneficiary group",
		SourceURL: commitmentManifestoURL, SourceReference: "Manifesto commitment 1 compared with the 2026-27 scheme register",
		Note: "The records address monthly assistance for women heads of households, but the commitment states ₹2,500 while the scheme record describes ₹1,000. They are not the same entitlement.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "3",
		TargetType: "scheme", TargetID: "social-security-pensions", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Overlapping pension beneficiary groups",
		SourceURL: commitmentManifestoURL, SourceReference: "Manifesto commitment 3 compared with the 2026-27 scheme register",
		Note: "Both records cover social-security pension beneficiaries. The commitment's ₹3,000 monthly amount is not established by the scheme register, so the link does not imply delivery of that amount.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "12",
		TargetType: "scheme", TargetID: "chief-minister-s-comprehensive-health-insurance-scheme", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Same family health-insurance policy area",
		SourceURL: commitmentManifestoURL, SourceReference: "Manifesto commitment 12 compared with the 2026-27 scheme register",
		Note: "Both records concern family health insurance, but the commitment states ₹25 lakh cover and the scheme record describes cover up to ₹5 lakh. This is a policy comparison, not fulfillment evidence.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "17",
		TargetType: "scheme", TargetID: "welfare-of-fisherfolk", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Same fishermen welfare and accident-support beneficiaries",
		SourceURL: commitmentManifestoURL, SourceReference: "Manifesto commitment 17 compared with the 2026-27 scheme register",
		Note: "The broader fishermen welfare programme overlaps with the commitment's accident-insurance objective, but the scheme record does not establish the pledged ₹25 lakh cover or fish-price terms.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-027",
		TargetType: "scheme", TargetID: "subsidies-and-grants-for-public-distribution-system", RelationshipType: "related",
		Confidence: "high", MatchBasis: "Doorstep delivery operates through the PDS system",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-027 and Citizen Budget scheme register",
		Note: "Doorstep ration delivery is a PDS delivery measure. Its ₹7.18 crore provision is distinct from the broader ₹14,000 crore food subsidy and must not be added as a duplicate programme total.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "16",
		TargetType: "scheme", TargetID: "welfare-of-fisherfolk", RelationshipType: "related",
		Confidence: "medium", MatchBasis: "Partial fishermen welfare overlap",
		SourceURL: commitmentManifestoURL, SourceReference: "Manifesto commitment 16 compared with the 2026-27 scheme register",
		Note: "The beneficiary group overlaps, but the scheme record does not establish the commitment's exact lean-season assistance or diesel-subsidy terms.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-014",
		TargetType: "scheme", TargetID: "dr-muthulakshmi-reddy-maternity-benefit-scheme", RelationshipType: "related",
		Confidence: "medium", MatchBasis: "Maternity-support service overlap",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-014 and Citizen Budget scheme register",
		Note: "Thai Care centres and the maternity benefit scheme support the same maternal-care continuum, but one is a service centre and the other is a benefit programme.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-020",
		TargetType: "scheme", TargetID: "comprehensive-road-infrastructure-development-programme", RelationshipType: "related",
		Confidence: "medium", MatchBasis: "Road maintenance and infrastructure overlap",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-020 and Citizen Budget scheme register",
		Note: "The announcement and scheme both concern road infrastructure, but the available records do not show that the Namma Salai maintenance provision is the same funding head as CRIDP.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-043",
		TargetType: "scheme", TargetID: "welfare-of-differently-abled", RelationshipType: "related",
		Confidence: "medium", MatchBasis: "Special-school and rehabilitation scope overlap",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 announcement A-043 and Citizen Budget scheme register",
		Note: "Nambikkai Illam institutions fall within the broader differently-abled welfare area, but the scheme register covers substantially more services and funding.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "13",
		TargetType: "budget_announcement", TargetID: "A-015", RelationshipType: "related",
		Confidence: "medium", MatchBasis: "Specific hospital-modernisation overlap",
		SourceURL: rbeSpeechURL, SourceReference: "Manifesto commitment 13 compared with RBE 2026-27 announcement A-015",
		Note: "The cancer hub-and-spoke system is a specific health-system improvement. It does not establish the commitment's annual check-ups or comprehensive hospital-modernisation scope.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "commitment", SourceID: "19",
		TargetType: "budget_announcement", TargetID: "A-049", RelationshipType: "related",
		Confidence: "medium", MatchBasis: "Partial piped-water delivery overlap",
		SourceURL: rbeSpeechURL, SourceReference: "Manifesto commitment 19 compared with RBE 2026-27 announcement A-049",
		Note: "The Chennai Ring Main Pipeline contributes to piped-water infrastructure in Chennai; it is not evidence of statewide universal household coverage.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-064",
		TargetType: "scheme", TargetID: "annal-ambedkar-overseas-higher-education-assistance-scheme", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same programme, target and Rs.131 crore estimated cost",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 paragraph 36 and Citizen Budget major ongoing schemes table",
		Note: "Both records describe the same Annal Ambedkar overseas higher-education assistance and the same Rs.131 crore estimated cost. This is one source value and must not be added across registers.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-068",
		TargetType: "scheme", TargetID: "iyothee-thass-pandithar-habitation-development-scheme", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same named scheme and Rs.300 crore figure",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 paragraph 40 and Citizen Budget major ongoing schemes table",
		Note: "Both records are the Iyothee Thass Pandithar Habitation Development Scheme and publish Rs.300 crore. The figure must not be added twice.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-069",
		TargetType: "scheme", TargetID: "aandror-membattu-thittam", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same named scheme and Rs.250 crore figure",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 paragraph 41 and Citizen Budget major ongoing schemes table",
		Note: "Both records are Aandror Membattu Thittam and publish Rs.250 crore. The figure must not be added twice.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-075",
		TargetType: "scheme", TargetID: "perunthalaivar-kamarajar-breakfast-scheme", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same breakfast scheme expansion and Rs.710 crore figure",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 paragraph 51 and Citizen Budget major ongoing schemes table",
		Note: "The speech describes the Perunthalaivar Kamarajar Breakfast Scheme expansion and the Citizen Budget lists the ongoing scheme at Rs.710 crore. This amount must not be added twice.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-088",
		TargetType: "scheme", TargetID: "free-milch-cows-to-women", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same beneficiary, scheme scope and Rs.57 crore figure",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 paragraph 74 and Citizen Budget major ongoing schemes table",
		Note: "Both records cover free milch cows for women and publish Rs.57 crore. This amount must not be added twice.", ReviewedBy: deliveryReviewBy,
	},
	{
		FiscalYear: transparencyFY, SourceType: "budget_announcement", SourceID: "A-107",
		TargetType: "scheme", TargetID: "comprehensive-road-infrastructure-development-programme", RelationshipType: "funds",
		Confidence: "high", MatchBasis: "Same named programme and Rs.9,300 crore figure",
		SourceURL: rbeSpeechURL, SourceReference: "RBE 2026-27 paragraph 114 and Citizen Budget major ongoing schemes table",
		Note: "Both records are the Comprehensive Road Infrastructure Development Programme and publish Rs.9,300 crore. This amount must not be added twice.", ReviewedBy: deliveryReviewBy,
	},
}

// SeedReviewedRelationships idempotently publishes the reviewed comparison set.
// It never creates a relationship unless both endpoint records exist.
func (s *DeliveryRelationshipStore) SeedReviewedRelationships(ctx context.Context) error {
	// Validate the complete replacement set before mutating generated rows. A
	// removed or renamed register record must fail closed without partially
	// publishing a linkbook.
	for _, raw := range curatedDeliveryRelationshipSeeds {
		in := NormalizeDeliveryRelationshipInput(raw)
		if err := ValidateDeliveryRelationshipInput(in); err != nil {
			return err
		}
		if err := s.validateReferences(ctx, in); err != nil {
			return err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		DELETE FROM delivery_record_relationships
		WHERE fiscal_year=$1 AND reviewed_by=$2`, transparencyFY, deliveryReviewBy); err != nil {
		return err
	}

	for _, raw := range curatedDeliveryRelationshipSeeds {
		in := NormalizeDeliveryRelationshipInput(raw)
		if _, err := tx.Exec(ctx, `
			INSERT INTO delivery_record_relationships
				(fiscal_year, source_type, source_id, target_type, target_id, relationship_type,
				 confidence, match_basis, source_url, source_reference, note, reviewed_by, reviewed_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,now())
			ON CONFLICT (fiscal_year, source_type, source_id, target_type, target_id, relationship_type)
			DO UPDATE SET confidence=EXCLUDED.confidence, match_basis=EXCLUDED.match_basis,
				source_url=EXCLUDED.source_url, source_reference=EXCLUDED.source_reference,
				note=EXCLUDED.note, reviewed_by=EXCLUDED.reviewed_by,
				reviewed_at=now(), updated_at=now()`,
			in.FiscalYear, in.SourceType, in.SourceID, in.TargetType, in.TargetID,
			in.RelationshipType, in.Confidence, in.MatchBasis, in.SourceURL,
			in.SourceReference, in.Note, in.ReviewedBy); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
