package api

import (
	"encoding/json"
)

type StartWindowUsage struct {
	Limit     int `json:"limit,omitzero"`
	Used      int `json:"used,omitzero"`
	Remaining int `json:"remaining,omitzero"`
}

type LimitsFieldsCurrentLimits struct {
	ActiveSandboxes         int  `json:"activeSandboxes,omitzero"`
	CreationRatePerMinute   int  `json:"creationRatePerMinute,omitzero"`
	CreationRequestsPerHour *int `json:"creationRequestsPerHour,omitzero"`
	CreationRequestsPerDay  *int `json:"creationRequestsPerDay,omitzero"`
}

type LimitsFieldsStandardLimits struct {
	ActiveSandboxes         int  `json:"activeSandboxes,omitzero"`
	CreationRatePerMinute   int  `json:"creationRatePerMinute,omitzero"`
	CreationRequestsPerHour *int `json:"creationRequestsPerHour,omitzero"`
	CreationRequestsPerDay  *int `json:"creationRequestsPerDay,omitzero"`
}

type LimitsFieldsTrialLimits struct {
	ActiveSandboxes         int  `json:"activeSandboxes,omitzero"`
	CreationRatePerMinute   int  `json:"creationRatePerMinute,omitzero"`
	CreationRequestsPerHour *int `json:"creationRequestsPerHour,omitzero"`
	CreationRequestsPerDay  *int `json:"creationRequestsPerDay,omitzero"`
}

type LimitsFieldsStartLimits struct {
	PerMinute int `json:"perMinute,omitzero"`
	PerHour   int `json:"perHour,omitzero"`
	PerDay    int `json:"perDay,omitzero"`
}

type LimitsFieldsWallet struct {
	BalanceDollars float64 `json:"balanceDollars,omitzero"`
}

type LimitsFieldsPlanIncluded struct {
	VMHours          float64 `json:"vmHours,omitzero"`
	VMHoursRemaining float64 `json:"vmHoursRemaining,omitzero"`
	PeriodEnd        *string `json:"periodEnd,omitzero"`
}

type LimitsFieldsOveragePricesStartBracketsItem struct {
	AboveMultiple float64 `json:"aboveMultiple,omitzero"`
	UpToMultiple  float64 `json:"upToMultiple,omitzero"`
	Dollars       float64 `json:"dollars,omitzero"`
}

type LimitsFieldsOveragePrices struct {
	VMHourDollars              float64                                      `json:"vmHourDollars,omitzero"`
	SavedSnapshotDayDollars    float64                                      `json:"savedSnapshotDayDollars,omitzero"`
	StartBrackets              []LimitsFieldsOveragePricesStartBracketsItem `json:"startBrackets,omitzero"`
	StartLimitMultiplier       float64                                      `json:"startLimitMultiplier,omitzero"`
	StartMinuteLimitMultiplier float64                                      `json:"startMinuteLimitMultiplier,omitzero"`
}

type LimitsFieldsStartLimitsWithWallet struct {
	PerMinute int `json:"perMinute,omitzero"`
	PerHour   int `json:"perHour,omitzero"`
	PerDay    int `json:"perDay,omitzero"`
}

type LimitsFieldsStarts struct {
	Unlimited bool             `json:"unlimited,omitzero"`
	Minute    StartWindowUsage `json:"minute,omitzero"`
	Hour      StartWindowUsage `json:"hour,omitzero"`
	Day       StartWindowUsage `json:"day,omitzero"`
}

type LimitsFieldsSandboxPlanTiersItem struct {
	Key                string  `json:"key,omitzero"`
	Dollars            float64 `json:"dollars,omitzero"`
	DisplayPrice       string  `json:"displayPrice,omitzero"`
	MaxActiveSandboxes int     `json:"maxActiveSandboxes,omitzero"`
	StartsPerMinute    int     `json:"startsPerMinute,omitzero"`
	StartsPerHour      int     `json:"startsPerHour,omitzero"`
	StartsPerDay       int     `json:"startsPerDay,omitzero"`
	IncludedSeconds    int     `json:"includedSeconds,omitzero"`
	Purchasable        bool    `json:"purchasable,omitzero"`
}

type LimitsFieldsMachineTypesItem struct {
	Type      string  `json:"type"` // small, default, large, xlarge
	Available bool    `json:"available"`
	Reason    *string `json:"reason"`
}

type LimitsFieldsFeaturesItem struct {
	Key                      string `json:"key"`
	Label                    string `json:"label"`
	MinPlanDollars           int    `json:"minPlanDollars"`
	NewAccountMinPlanDollars int    `json:"newAccountMinPlanDollars"`
	Available                bool   `json:"available"`
	Kept                     bool   `json:"kept"`
}

type LimitsFieldsGiftLimit struct {
	MaxActiveSandboxes *int    `json:"maxActiveSandboxes,omitzero"`
	MaxTTLSeconds      *int    `json:"maxTtlSeconds,omitzero"`
	Line               *string `json:"line,omitzero"`
	Message            string  `json:"message,omitzero"`
}

type LimitsFields struct {
	AccessTier                    string                             `json:"accessTier,omitzero"`
	BlockedReason                 *string                            `json:"blockedReason,omitzero"`
	CurrentLimits                 LimitsFieldsCurrentLimits          `json:"currentLimits,omitzero"`
	StandardLimits                LimitsFieldsStandardLimits         `json:"standardLimits,omitzero"`
	TrialLimits                   LimitsFieldsTrialLimits            `json:"trialLimits,omitzero"`
	UpgradeEffects                map[string]json.RawMessage         `json:"upgradeEffects,omitzero"`
	CanStart                      bool                               `json:"canStart"`
	CheckoutRequired              bool                               `json:"checkoutRequired,omitzero"`
	StartBlockedReason            *string                            `json:"startBlockedReason,omitzero"`
	ContactMessage                *string                            `json:"contactMessage,omitzero"`
	ActiveSandboxes               int                                `json:"activeSandboxes"`
	ActiveStates                  []string                           `json:"activeStates,omitzero"`
	MaxActiveSandboxes            int                                `json:"maxActiveSandboxes"`
	MaxCreationRequestsPerMinute  int                                `json:"maxCreationRequestsPerMinute,omitzero"`
	MaxCreationRequestsPerDay     *int                               `json:"maxCreationRequestsPerDay,omitzero"`
	StartLimits                   *LimitsFieldsStartLimits           `json:"startLimits,omitzero"`
	Wallet                        *LimitsFieldsWallet                `json:"wallet,omitzero"`
	PlanIncluded                  *LimitsFieldsPlanIncluded          `json:"planIncluded,omitzero"`
	OveragePrices                 LimitsFieldsOveragePrices          `json:"overagePrices,omitzero"`
	NextStartDollars              *float64                           `json:"nextStartDollars,omitzero"`
	StartLimitsWithWallet         *LimitsFieldsStartLimitsWithWallet `json:"startLimitsWithWallet,omitzero"`
	Starts                        LimitsFieldsStarts                 `json:"starts,omitzero"`
	CreditBalanceHours            *float64                           `json:"creditBalanceHours,omitzero"`
	PackBalanceHours              float64                            `json:"packBalanceHours,omitzero"`
	PackBalanceDollars            float64                            `json:"packBalanceDollars,omitzero"`
	HasPaymentHistory             bool                               `json:"hasPaymentHistory,omitzero"`
	SubscriptionQuotaSeconds      int                                `json:"subscriptionQuotaSeconds,omitzero"`
	SubscriptionRemainingSeconds  int                                `json:"subscriptionRemainingSeconds,omitzero"`
	PackBalanceSeconds            int                                `json:"packBalanceSeconds,omitzero"`
	CreditPurchasedSeconds        int                                `json:"creditPurchasedSeconds,omitzero"`
	CreditUsedSeconds             int                                `json:"creditUsedSeconds,omitzero"`
	LiveUsageSeconds              int                                `json:"liveUsageSeconds,omitzero"`
	CreditSecondsPerDollar        int                                `json:"creditSecondsPerDollar,omitzero"`
	SandboxPlanKey                string                             `json:"sandboxPlanKey,omitzero"`
	SandboxPlanDollars            float64                            `json:"sandboxPlanDollars,omitzero"`
	SandboxPlanTiers              []LimitsFieldsSandboxPlanTiersItem `json:"sandboxPlanTiers,omitzero"`
	AccountPlan                   string                             `json:"accountPlan,omitzero"`
	Plan                          *string                            `json:"plan,omitzero"`
	PlanName                      *string                            `json:"planName,omitzero"`
	ServiceAccount                bool                               `json:"serviceAccount,omitzero"`
	Unlimited                     bool                               `json:"unlimited,omitzero"`
	HasSeatPlan                   bool                               `json:"hasSeatPlan,omitzero"`
	Last24HUsageSeconds           int                                `json:"last24hUsageSeconds,omitzero"`
	TrialComputeCapSeconds        *int                               `json:"trialComputeCapSeconds,omitzero"`
	TrialComputeUsedSeconds       *int                               `json:"trialComputeUsedSeconds,omitzero"`
	TrialLine                     *string                            `json:"trialLine,omitzero"`
	MachineTypes                  []LimitsFieldsMachineTypesItem     `json:"machineTypes,omitzero"`
	Features                      []LimitsFieldsFeaturesItem         `json:"features,omitzero"`
	GiftLimit                     *LimitsFieldsGiftLimit             `json:"giftLimit,omitzero"`
	BillingStatus                 string                             `json:"billingStatus"`
	SubscriptionStatus            *string                            `json:"subscriptionStatus,omitzero"`
	SubscriptionCancelAtPeriodEnd bool                               `json:"subscriptionCancelAtPeriodEnd,omitzero"`
	HasSubscription               bool                               `json:"hasSubscription,omitzero"`
	SubscriptionTrialEndsAt       *string                            `json:"subscriptionTrialEndsAt,omitzero"`
	SubscriptionCurrentPeriodEnd  *string                            `json:"subscriptionCurrentPeriodEnd,omitzero"`
	CreditBalanceSeconds          int                                `json:"creditBalanceSeconds,omitzero"`
	TeamID                        string                             `json:"teamId,omitzero"`
	TeamRole                      string                             `json:"teamRole,omitzero"`
}

type LimitsResponseCurrentLimits struct {
	ActiveSandboxes         int  `json:"activeSandboxes,omitzero"`
	CreationRatePerMinute   int  `json:"creationRatePerMinute,omitzero"`
	CreationRequestsPerHour *int `json:"creationRequestsPerHour,omitzero"`
	CreationRequestsPerDay  *int `json:"creationRequestsPerDay,omitzero"`
}

type LimitsResponseStandardLimits struct {
	ActiveSandboxes         int  `json:"activeSandboxes,omitzero"`
	CreationRatePerMinute   int  `json:"creationRatePerMinute,omitzero"`
	CreationRequestsPerHour *int `json:"creationRequestsPerHour,omitzero"`
	CreationRequestsPerDay  *int `json:"creationRequestsPerDay,omitzero"`
}

type LimitsResponseTrialLimits struct {
	ActiveSandboxes         int  `json:"activeSandboxes,omitzero"`
	CreationRatePerMinute   int  `json:"creationRatePerMinute,omitzero"`
	CreationRequestsPerHour *int `json:"creationRequestsPerHour,omitzero"`
	CreationRequestsPerDay  *int `json:"creationRequestsPerDay,omitzero"`
}

type LimitsResponseStartLimits struct {
	PerMinute int `json:"perMinute,omitzero"`
	PerHour   int `json:"perHour,omitzero"`
	PerDay    int `json:"perDay,omitzero"`
}

type LimitsResponseWallet struct {
	BalanceDollars float64 `json:"balanceDollars,omitzero"`
}

type LimitsResponsePlanIncluded struct {
	VMHours          float64 `json:"vmHours,omitzero"`
	VMHoursRemaining float64 `json:"vmHoursRemaining,omitzero"`
	PeriodEnd        *string `json:"periodEnd,omitzero"`
}

type LimitsResponseOveragePricesStartBracketsItem struct {
	AboveMultiple float64 `json:"aboveMultiple,omitzero"`
	UpToMultiple  float64 `json:"upToMultiple,omitzero"`
	Dollars       float64 `json:"dollars,omitzero"`
}

type LimitsResponseOveragePrices struct {
	VMHourDollars              float64                                        `json:"vmHourDollars,omitzero"`
	SavedSnapshotDayDollars    float64                                        `json:"savedSnapshotDayDollars,omitzero"`
	StartBrackets              []LimitsResponseOveragePricesStartBracketsItem `json:"startBrackets,omitzero"`
	StartLimitMultiplier       float64                                        `json:"startLimitMultiplier,omitzero"`
	StartMinuteLimitMultiplier float64                                        `json:"startMinuteLimitMultiplier,omitzero"`
}

type LimitsResponseStartLimitsWithWallet struct {
	PerMinute int `json:"perMinute,omitzero"`
	PerHour   int `json:"perHour,omitzero"`
	PerDay    int `json:"perDay,omitzero"`
}

type LimitsResponseStarts struct {
	Unlimited bool             `json:"unlimited,omitzero"`
	Minute    StartWindowUsage `json:"minute,omitzero"`
	Hour      StartWindowUsage `json:"hour,omitzero"`
	Day       StartWindowUsage `json:"day,omitzero"`
}

type LimitsResponseSandboxPlanTiersItem struct {
	Key                string  `json:"key,omitzero"`
	Dollars            float64 `json:"dollars,omitzero"`
	DisplayPrice       string  `json:"displayPrice,omitzero"`
	MaxActiveSandboxes int     `json:"maxActiveSandboxes,omitzero"`
	StartsPerMinute    int     `json:"startsPerMinute,omitzero"`
	StartsPerHour      int     `json:"startsPerHour,omitzero"`
	StartsPerDay       int     `json:"startsPerDay,omitzero"`
	IncludedSeconds    int     `json:"includedSeconds,omitzero"`
	Purchasable        bool    `json:"purchasable,omitzero"`
}

type LimitsResponseMachineTypesItem struct {
	Type      string  `json:"type"` // small, default, large, xlarge
	Available bool    `json:"available"`
	Reason    *string `json:"reason"`
}

type LimitsResponseFeaturesItem struct {
	Key                      string `json:"key"`
	Label                    string `json:"label"`
	MinPlanDollars           int    `json:"minPlanDollars"`
	NewAccountMinPlanDollars int    `json:"newAccountMinPlanDollars"`
	Available                bool   `json:"available"`
	Kept                     bool   `json:"kept"`
}

type LimitsResponseGiftLimit struct {
	MaxActiveSandboxes *int    `json:"maxActiveSandboxes,omitzero"`
	MaxTTLSeconds      *int    `json:"maxTtlSeconds,omitzero"`
	Line               *string `json:"line,omitzero"`
	Message            string  `json:"message,omitzero"`
}

type LimitsResponseStartsByHourItem struct {
	At     string `json:"at"`
	Starts int    `json:"starts"`
}

type LimitsResponseNextSeat struct {
	StartsPerMinute    int `json:"startsPerMinute"`
	StartsPerHour      int `json:"startsPerHour"`
	StartsPerDay       int `json:"startsPerDay"`
	MaxActiveSandboxes int `json:"maxActiveSandboxes"`
}

type LimitsResponse struct {
	OK                            bool                                 `json:"ok"`
	Type                          string                               `json:"type"`
	AccessTier                    string                               `json:"accessTier,omitzero"`
	BlockedReason                 *string                              `json:"blockedReason,omitzero"`
	CurrentLimits                 LimitsResponseCurrentLimits          `json:"currentLimits,omitzero"`
	StandardLimits                LimitsResponseStandardLimits         `json:"standardLimits,omitzero"`
	TrialLimits                   LimitsResponseTrialLimits            `json:"trialLimits,omitzero"`
	UpgradeEffects                map[string]json.RawMessage           `json:"upgradeEffects,omitzero"`
	CanStart                      bool                                 `json:"canStart"`
	CheckoutRequired              bool                                 `json:"checkoutRequired,omitzero"`
	StartBlockedReason            *string                              `json:"startBlockedReason,omitzero"`
	ContactMessage                *string                              `json:"contactMessage,omitzero"`
	ActiveSandboxes               int                                  `json:"activeSandboxes"`
	ActiveStates                  []string                             `json:"activeStates,omitzero"`
	MaxActiveSandboxes            int                                  `json:"maxActiveSandboxes"`
	MaxCreationRequestsPerMinute  int                                  `json:"maxCreationRequestsPerMinute,omitzero"`
	MaxCreationRequestsPerDay     *int                                 `json:"maxCreationRequestsPerDay,omitzero"`
	StartLimits                   *LimitsResponseStartLimits           `json:"startLimits,omitzero"`
	Wallet                        *LimitsResponseWallet                `json:"wallet,omitzero"`
	PlanIncluded                  *LimitsResponsePlanIncluded          `json:"planIncluded,omitzero"`
	OveragePrices                 LimitsResponseOveragePrices          `json:"overagePrices,omitzero"`
	NextStartDollars              *float64                             `json:"nextStartDollars,omitzero"`
	StartLimitsWithWallet         *LimitsResponseStartLimitsWithWallet `json:"startLimitsWithWallet,omitzero"`
	Starts                        LimitsResponseStarts                 `json:"starts,omitzero"`
	CreditBalanceHours            *float64                             `json:"creditBalanceHours,omitzero"`
	PackBalanceHours              float64                              `json:"packBalanceHours,omitzero"`
	PackBalanceDollars            float64                              `json:"packBalanceDollars,omitzero"`
	HasPaymentHistory             bool                                 `json:"hasPaymentHistory,omitzero"`
	SubscriptionQuotaSeconds      int                                  `json:"subscriptionQuotaSeconds,omitzero"`
	SubscriptionRemainingSeconds  int                                  `json:"subscriptionRemainingSeconds,omitzero"`
	PackBalanceSeconds            int                                  `json:"packBalanceSeconds,omitzero"`
	CreditPurchasedSeconds        int                                  `json:"creditPurchasedSeconds,omitzero"`
	CreditUsedSeconds             int                                  `json:"creditUsedSeconds,omitzero"`
	LiveUsageSeconds              int                                  `json:"liveUsageSeconds,omitzero"`
	CreditSecondsPerDollar        int                                  `json:"creditSecondsPerDollar,omitzero"`
	SandboxPlanKey                string                               `json:"sandboxPlanKey,omitzero"`
	SandboxPlanDollars            float64                              `json:"sandboxPlanDollars,omitzero"`
	SandboxPlanTiers              []LimitsResponseSandboxPlanTiersItem `json:"sandboxPlanTiers,omitzero"`
	AccountPlan                   string                               `json:"accountPlan,omitzero"`
	Plan                          *string                              `json:"plan,omitzero"`
	PlanName                      *string                              `json:"planName,omitzero"`
	ServiceAccount                bool                                 `json:"serviceAccount,omitzero"`
	Unlimited                     bool                                 `json:"unlimited,omitzero"`
	HasSeatPlan                   bool                                 `json:"hasSeatPlan,omitzero"`
	Last24HUsageSeconds           int                                  `json:"last24hUsageSeconds,omitzero"`
	TrialComputeCapSeconds        *int                                 `json:"trialComputeCapSeconds,omitzero"`
	TrialComputeUsedSeconds       *int                                 `json:"trialComputeUsedSeconds,omitzero"`
	TrialLine                     *string                              `json:"trialLine,omitzero"`
	MachineTypes                  []LimitsResponseMachineTypesItem     `json:"machineTypes,omitzero"`
	Features                      []LimitsResponseFeaturesItem         `json:"features,omitzero"`
	GiftLimit                     *LimitsResponseGiftLimit             `json:"giftLimit,omitzero"`
	BillingStatus                 string                               `json:"billingStatus"`
	SubscriptionStatus            *string                              `json:"subscriptionStatus,omitzero"`
	SubscriptionCancelAtPeriodEnd bool                                 `json:"subscriptionCancelAtPeriodEnd,omitzero"`
	HasSubscription               bool                                 `json:"hasSubscription,omitzero"`
	SubscriptionTrialEndsAt       *string                              `json:"subscriptionTrialEndsAt,omitzero"`
	SubscriptionCurrentPeriodEnd  *string                              `json:"subscriptionCurrentPeriodEnd,omitzero"`
	CreditBalanceSeconds          int                                  `json:"creditBalanceSeconds,omitzero"`
	TeamID                        string                               `json:"teamId,omitzero"`
	TeamRole                      string                               `json:"teamRole,omitzero"`
	StartsByHour                  []LimitsResponseStartsByHourItem     `json:"startsByHour,omitzero"`
	PastDue                       bool                                 `json:"pastDue,omitzero"`
	TrialBlocked                  bool                                 `json:"trialBlocked,omitzero"`
	NextSeat                      *LimitsResponseNextSeat              `json:"nextSeat,omitzero"`
	LinearSeats                   int                                  `json:"linearSeats,omitzero"`
	StartRateMultiplier           float64                              `json:"startRateMultiplier,omitzero"`
}

type LimitsParams struct {
	Org      string
	XBoatOrg string
	Include  []string
	TeamID   string
}
