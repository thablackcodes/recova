package dispute

import "strings"

type EvidenceKind string

const (
	EvidenceDeliveryProof  EvidenceKind = "delivery_proof"
	EvidenceInvoice        EvidenceKind = "invoice"
	EvidenceReceipt        EvidenceKind = "receipt"
	EvidenceLog            EvidenceKind = "log"
	EvidenceCorrespondence EvidenceKind = "correspondence"
	EvidenceRefundProof    EvidenceKind = "refund_proof"
	EvidenceOther          EvidenceKind = "other"
)

func ValidEvidenceKind(k EvidenceKind) bool {
	switch k {
	case EvidenceDeliveryProof, EvidenceInvoice, EvidenceReceipt, EvidenceLog,
		EvidenceCorrespondence, EvidenceRefundProof, EvidenceOther:
		return true
	default:
		return false
	}
}

var ReasonPlaybook = map[string][]EvidenceKind{
	"fraudulent":            {EvidenceLog, EvidenceCorrespondence},
	"unauthorized":          {EvidenceLog, EvidenceCorrespondence},
	"duplicate":             {EvidenceReceipt, EvidenceLog},
	"product_not_received":  {EvidenceDeliveryProof, EvidenceLog},
	"not_as_described":      {EvidenceDeliveryProof, EvidenceCorrespondence, EvidenceReceipt},
	"credit_not_processed":  {EvidenceRefundProof, EvidenceCorrespondence},
	"subscription_canceled": {EvidenceInvoice, EvidenceLog, EvidenceCorrespondence},
	"unrecognized":          {EvidenceReceipt, EvidenceCorrespondence},
	"currency_mismatch":     {EvidenceInvoice, EvidenceReceipt},
	"processing_error":      {EvidenceLog, EvidenceCorrespondence},
	"":                      {EvidenceReceipt},
}

func DefaultEvidenceForReason(code string) []EvidenceKind {
	code = strings.ToLower(strings.TrimSpace(code))
	if kinds, ok := ReasonPlaybook[code]; ok {
		return kinds
	}
	return []EvidenceKind{EvidenceReceipt, EvidenceCorrespondence}
}
