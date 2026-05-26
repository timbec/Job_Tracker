package models

const (
	SourceUpwork   = "Upwork"
	SourceLinkedIn = "LinkedIn"
	SourceBandana  = "Bandana"
	SourceDirect   = "Direct"
	SourceOther    = "Other"

	DecisionApply = "apply"
	DecisionSkip  = "skip"
	DecisionMaybe = "maybe"

	OutcomePending     = "pending"
	OutcomeNoResponse  = "no_response"
	OutcomeInterviewing = "interviewing"
	OutcomeRejected    = "rejected"
	OutcomeOffer       = "offer"
)

var ValidSources = []string{SourceUpwork, SourceLinkedIn, SourceBandana, SourceDirect, SourceOther}
var ValidDecisions = []string{DecisionApply, DecisionSkip, DecisionMaybe}
var ValidOutcomes = []string{OutcomePending, OutcomeNoResponse, OutcomeInterviewing, OutcomeRejected, OutcomeOffer}

type Job struct {
	ID             int64
	Title          string
	Company        string
	Source         string
	URL            string
	DatePosted     string
	DateSeen       string
	Decision       string
	DecisionReason string
	Outcome        string
	Notes          string
	CreatedAt      string
	UpdatedAt      string
}

func IsValidSource(s string) bool {
	for _, v := range ValidSources {
		if v == s {
			return true
		}
	}
	return false
}

func IsValidDecision(s string) bool {
	for _, v := range ValidDecisions {
		if v == s {
			return true
		}
	}
	return false
}

func IsValidOutcome(s string) bool {
	for _, v := range ValidOutcomes {
		if v == s {
			return true
		}
	}
	return false
}
