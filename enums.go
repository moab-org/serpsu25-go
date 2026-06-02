package serpsu25

import (
	"encoding/json"
	"fmt"
)

// JobStatus is the current state of a project's check job.
type JobStatus int

const (
	JobStatusPaused             JobStatus = 0
	JobStatusRunning            JobStatus = 1
	JobStatusFailed             JobStatus = 2
	JobStatusWaitingForApproval JobStatus = 3
	JobStatusQueued             JobStatus = 4
)

// SessionStatus is the state of a project check session.
type SessionStatus int

const (
	SessionStatusWaitingForApproval SessionStatus = 0
	SessionStatusPending            SessionStatus = 1
	SessionStatusAccepted           SessionStatus = 2
	SessionStatusRunning            SessionStatus = 3
	SessionStatusCompleted          SessionStatus = 4
	SessionStatusPaused             SessionStatus = 5
	SessionStatusFailed             SessionStatus = 6
	SessionStatusRejected           SessionStatus = 7
	SessionStatusQueued             SessionStatus = 8
)

// SearchSystem identifies the search engine of a check parameter.
type SearchSystem int

const (
	SearchSystemYandex SearchSystem = 0
	SearchSystemGoogle SearchSystem = 1
)

// Device is the device class of a check parameter.
type Device int

const (
	DeviceAll     Device = 0
	DeviceDesktop Device = 1
	DevicePhone   Device = 2
	DeviceTablet  Device = 3
)

// Top is the SERP depth of a check parameter. NOTE: this is an index enum
// (0=Top10, 1=Top50, 2=Top100); some payloads (e.g. ReportParameterView.top)
// instead carry the raw depth value 10/50/100 — see the inventory note per field.
type Top int

const (
	TopTop10  Top = 0
	TopTop50  Top = 1
	TopTop100 Top = 2
)

// SearchDomainType is the regional search domain of a check parameter.
type SearchDomainType int

const (
	SearchDomainRu  SearchDomainType = 0
	SearchDomainBy  SearchDomainType = 1
	SearchDomainKz  SearchDomainType = 2
	SearchDomainCom SearchDomainType = 3
)

// Language is the interface/search language of a check parameter.
type Language int

const (
	LanguageNone       Language = 0
	LanguageRussian    Language = 1
	LanguageUkrainian  Language = 2
	LanguageBelarusian Language = 3
	LanguageKazakh     Language = 4
	LanguageGerman     Language = 5
	LanguageTurkish    Language = 6
	LanguageFrench     Language = 7
	LanguageEnglish    Language = 8
)

// Syntax is the Wordstat frequency syntax.
type Syntax int

const (
	SyntaxNoQuotes                  Syntax = 0
	SyntaxQuotes                    Syntax = 1
	SyntaxQuotesExclamation         Syntax = 2
	SyntaxBrackets                  Syntax = 3
	SyntaxBracketsExclamation       Syntax = 4
	SyntaxBracketsQuotesExclamation Syntax = 5
)

// ProjectPermission is a project access permission. It is a [Flags] bitmask.
type ProjectPermission int

const (
	PermissionNone           ProjectPermission = 0
	PermissionView           ProjectPermission = 1
	PermissionEdit           ProjectPermission = 2
	PermissionCheckPositions ProjectPermission = 4
	PermissionSharing        ProjectPermission = 8
)

// TransferStatus is the state of a project ownership transfer.
type TransferStatus int

const (
	TransferStatusPending   TransferStatus = 0
	TransferStatusCompleted TransferStatus = 1
	TransferStatusCancelled TransferStatus = 2
	TransferStatusExpired   TransferStatus = 3
)

// PhraseStatus marks whether an imported phrase is new or matched to an existing one.
type PhraseStatus int

const (
	PhraseStatusNew    PhraseStatus = 0
	PhraseStatusExists PhraseStatus = 1
)

// Accuracy is the URL-matching accuracy of a check.
type Accuracy int

const (
	AccuracyOccurrence Accuracy = 0
	AccuracyAccurate   Accuracy = 1
	AccuracySubdomains Accuracy = 2
)

// ChartPointType identifies a chart series/value type.
type ChartPointType int

const (
	ChartPointTop1_3Abs           ChartPointType = 0
	ChartPointTop1_10Abs          ChartPointType = 1
	ChartPointTop11_30Abs         ChartPointType = 2
	ChartPointTop31_50Abs         ChartPointType = 3
	ChartPointTop51_100Abs        ChartPointType = 4
	ChartPointTopBeyond100Abs     ChartPointType = 5
	ChartPointTop1_3Percent       ChartPointType = 6
	ChartPointTop1_10Percent      ChartPointType = 7
	ChartPointTop11_30Percent     ChartPointType = 8
	ChartPointTop31_50Percent     ChartPointType = 9
	ChartPointTop51_100Percent    ChartPointType = 10
	ChartPointTopBeyond100Percent ChartPointType = 11
	ChartPointVisibility          ChartPointType = 12
	ChartPointAveragePosition     ChartPointType = 13
	ChartPointTrend               ChartPointType = 14
)

// DayOfWeek is a scheduler day-of-week value.
type DayOfWeek int

const (
	DayOfWeekSunday    DayOfWeek = 0
	DayOfWeekMonday    DayOfWeek = 1
	DayOfWeekTuesday   DayOfWeek = 2
	DayOfWeekWednesday DayOfWeek = 3
	DayOfWeekThursday  DayOfWeek = 4
	DayOfWeekFriday    DayOfWeek = 5
	DayOfWeekSaturday  DayOfWeek = 6
)

// LaunchSource identifies what triggered a check launch.
type LaunchSource int

const (
	LaunchSourceUser     LaunchSource = 0
	LaunchSourceSchedule LaunchSource = 1
)

// SharingType filters which projects to list.
type SharingType int

const (
	SharingTypeAllProjects       SharingType = 0
	SharingTypeMyProjects        SharingType = 1
	SharingTypeDelegatedProjects SharingType = 2
)

// Step is a project creation wizard step.
type Step int

const (
	StepNone          Step = 0
	StepNameURL       Step = 1
	StepSourcePhrases Step = 2
	StepCompetitors   Step = 3
	StepScheduler     Step = 4
	StepParams        Step = 5
	StepLast          Step = 6
)

// SchedulerParams is the scheduling mode of a project's scheduler.
type SchedulerParams int

const (
	SchedulerParamsDaily               SchedulerParams = 0
	SchedulerParamsWeekly              SchedulerParams = 1
	SchedulerParamsManually            SchedulerParams = 2
	SchedulerParamsByDays              SchedulerParams = 3
	SchedulerParamsMonthly             SchedulerParams = 4
	SchedulerParamsSpecificDate        SchedulerParams = 5
	SchedulerParamsNthDayOfWeekInMonth SchedulerParams = 6
)

// ImportChangeType is the per-row change kind in an import diff.
type ImportChangeType int

const (
	ImportChangeUnchanged ImportChangeType = 0
	ImportChangeAdded     ImportChangeType = 1
	ImportChangeDeleted   ImportChangeType = 2
	ImportChangeModified  ImportChangeType = 3
	ImportChangeRestored  ImportChangeType = 4
)

// SkipReason explains why a project was skipped when starting a session.
type SkipReason int

const (
	SkipReasonNotFound          SkipReason = 0
	SkipReasonNoValidParameters SkipReason = 1
	SkipReasonAlreadyRunning    SkipReason = 2
	SkipReasonProjectHidden     SkipReason = 3
)

// ReportMode is a report mode.
type ReportMode int

const (
	ReportModePositions ReportMode = 0
	ReportModeHistory   ReportMode = 1
)

// PhraseSource is where phrases are taken from during creation/import.
type PhraseSource int

const (
	PhraseSourcePhrasesList PhraseSource = 0
	PhraseSourceFile        PhraseSource = 1
)

// ResumeMode controls how a paused session is resumed. It is serialized as a JSON string.
type ResumeMode int

const (
	ResumeAuto     ResumeMode = 0
	ResumeContinue ResumeMode = 1
	ResumeFresh    ResumeMode = 2
)

var resumeModeNames = map[ResumeMode]string{
	ResumeAuto:     "Auto",
	ResumeContinue: "Continue",
	ResumeFresh:    "Fresh",
}

func (m ResumeMode) String() string { return resumeModeNames[m] }

func (m ResumeMode) MarshalJSON() ([]byte, error) {
	name, ok := resumeModeNames[m]
	if !ok {
		return nil, fmt.Errorf("serpsu25: unknown ResumeMode %d", int(m))
	}
	return json.Marshal(name)
}

func (m *ResumeMode) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, v := range resumeModeNames {
		if v == s {
			*m = k
			return nil
		}
	}
	return fmt.Errorf("serpsu25: unknown ResumeMode %q", s)
}

// QuickFilter is a report fast-filter. It is serialized as a JSON string.
type QuickFilter int

const (
	QuickFilterTop10In       QuickFilter = 0
	QuickFilterTop10Out      QuickFilter = 1
	QuickFilterTop100In      QuickFilter = 2
	QuickFilterTop100Out     QuickFilter = 3
	QuickFilterPositionsUp   QuickFilter = 4
	QuickFilterPositionsDown QuickFilter = 5
	QuickFilterStrongDown    QuickFilter = 6
)

var quickFilterNames = map[QuickFilter]string{
	QuickFilterTop10In:       "Top10In",
	QuickFilterTop10Out:      "Top10Out",
	QuickFilterTop100In:      "Top100In",
	QuickFilterTop100Out:     "Top100Out",
	QuickFilterPositionsUp:   "PositionsUp",
	QuickFilterPositionsDown: "PositionsDown",
	QuickFilterStrongDown:    "StrongDown",
}

func (f QuickFilter) String() string { return quickFilterNames[f] }

func (f QuickFilter) MarshalJSON() ([]byte, error) {
	name, ok := quickFilterNames[f]
	if !ok {
		return nil, fmt.Errorf("serpsu25: unknown QuickFilter %d", int(f))
	}
	return json.Marshal(name)
}

func (f *QuickFilter) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, v := range quickFilterNames {
		if v == s {
			*f = k
			return nil
		}
	}
	return fmt.Errorf("serpsu25: unknown QuickFilter %q", s)
}

// EndpointType identifies a parser endpoint. When used as a JSON map key it is
// serialized as the enum name; it therefore marshals to/from a JSON string.
type EndpointType int

const (
	EndpointTypeNone     EndpointType = 0
	EndpointTypeYandex   EndpointType = 1
	EndpointTypeGoogle   EndpointType = 2
	EndpointTypeWordStat EndpointType = 3
)

var endpointTypeNames = map[EndpointType]string{
	EndpointTypeNone:     "None",
	EndpointTypeYandex:   "Yandex",
	EndpointTypeGoogle:   "Google",
	EndpointTypeWordStat: "WordStat",
}

func (e EndpointType) String() string { return endpointTypeNames[e] }

func (e EndpointType) MarshalJSON() ([]byte, error) {
	name, ok := endpointTypeNames[e]
	if !ok {
		return nil, fmt.Errorf("serpsu25: unknown EndpointType %d", int(e))
	}
	return json.Marshal(name)
}

func (e *EndpointType) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, v := range endpointTypeNames {
		if v == s {
			*e = k
			return nil
		}
	}
	return fmt.Errorf("serpsu25: unknown EndpointType %q", s)
}

func (e EndpointType) MarshalText() ([]byte, error) {
	name, ok := endpointTypeNames[e]
	if !ok {
		return nil, fmt.Errorf("serpsu25: unknown EndpointType %d", int(e))
	}
	return []byte(name), nil
}

func (e *EndpointType) UnmarshalText(b []byte) error {
	s := string(b)
	for k, v := range endpointTypeNames {
		if v == s {
			*e = k
			return nil
		}
	}
	return fmt.Errorf("serpsu25: unknown EndpointType %q", s)
}
