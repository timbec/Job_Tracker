package models

const (
	SourceUpwork     = "Upwork"
	SourceLinkedIn   = "LinkedIn"
	SourceBandana    = "Bandana"
	SourceDirect     = "Direct"
	SourceGreenhouse = "Greenhouse"
	SourceLever      = "Lever"
	SourceAshby      = "Ashby"
	SourceHN         = "HN"
	SourceOther      = "Other"

	DecisionUnreviewed = "unreviewed"
	DecisionApply      = "apply"
	DecisionSkip       = "skip"
	DecisionMaybe      = "maybe"

	OutcomePending      = "pending"
	OutcomeNoResponse   = "no_response"
	OutcomeInterviewing = "interviewing"
	OutcomeRejected     = "rejected"
	OutcomeOffer        = "offer"
)

var ValidSources = []string{SourceUpwork, SourceLinkedIn, SourceBandana, SourceDirect, SourceGreenhouse, SourceLever, SourceAshby, SourceHN, SourceOther}
var ValidDecisions = []string{DecisionUnreviewed, DecisionApply, DecisionSkip, DecisionMaybe}
var ValidOutcomes = []string{OutcomePending, OutcomeNoResponse, OutcomeInterviewing, OutcomeRejected, OutcomeOffer}

type Job struct {
	ID             int64
	Title          string
	Company        string
	Source         string
	ExternalID     string
	URL            string
	Location       string
	Description    string
	DatePosted     string
	DateSeen       string
	LastSeen       string
	Decision       string
	DecisionReason string
	Outcome        string
	Notes          string
	CreatedAt      string
	UpdatedAt      string
}

type Skill struct {
	ID       int64
	Name     string
	Category string
}

type JobSkill struct {
	JobID    int64
	SkillID  int64
	Required bool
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
