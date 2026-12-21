// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// TLDMetadata The metadata for the TLD
type TLDMetadata struct {
	// The period in days in which a domain may be deleted and a conditional refund can be claimed
	AddGracePeriod *int32 `json:"addGracePeriod,omitempty"`
	// Whether or not the auth code can be auto regenerated
	AdjustableAuthCode bool `json:"adjustableAuthCode"`
	// Restrictions on the admin contact
	AdminContacts *ContactRestrictions `json:"adminContacts,omitempty"`
	// The supported DNSSEC algorithms
	AllowedDNSSECAlgorithms []int32 `json:"allowedDnssecAlgorithms,omitempty"`
	// Maximum number of allowed DNSSEC record types
	AllowedDNSSECRecords *int32 `json:"allowedDnssecRecords,omitempty"`
	// List of supported periods for automatic domain renewal, in months
	AutoRenewDomainPeriods []int32 `json:"autoRenewDomainPeriods"`
	// The period in days in which an auto renewed domain may be deleted and a conditional refund can be claimed
	AutoRenewGracePeriod *int32 `json:"autoRenewGracePeriod,omitempty"`
	// Restrictions on the billing contact
	BillingContacts *ContactRestrictions `json:"billingContacts,omitempty"`
	// Registry specific contact properties
	ContactProperties []MetadataProperty `json:"contactProperties,omitempty"`
	// List of supported periods with domain creation, in months
	CreateDomainPeriods []int32 `json:"createDomainPeriods"`
	// Whether or not the domain creation is dependent on the registrant being validated
	CreationRequiresPreValidation bool `json:"creationRequiresPreValidation"`
	// The verification requirements for the registrant
	VerificationRequirements []VerificationRequirement `json:"verificationRequirements,omitempty"`
	// Whether or not the auth code can be customized
	CustomAuthcodeSupport bool `json:"customAuthcodeSupport"`
	// Syntax restrictions on the domain name
	DomainSyntax *DomainSyntax `json:"domainSyntax,omitempty"`
	// The offset for the expiry date when the automatic domain renewal is started, in seconds
	ExpiryDateOffset *int32 `json:"expiryDateOffset,omitempty"`
	// Restrictions on the name servers of the domain
	Nameservers *NameserverRestrictions `json:"nameservers,omitempty"`
	// Restrictions on the addresses of a host
	Hosts *HostRestrictionsResponse `json:"hosts,omitempty"`
	// Domain deletion confirmation awaited by the registry, in days
	PendingDeletePeriod *int32 `json:"pendingDeletePeriod,omitempty"`
	// Supported client domain statuses
	PossibleClientDomainStatuses []DomainStatus `json:"possibleClientDomainStatuses,omitempty"`
	// The period in days in which a deleted domain can be restored
	RedemptionPeriod *int32 `json:"redemptionPeriod,omitempty"`
	// Restrictions on the registrant contact
	Registrant *RegistrantRestrictions `json:"registrant,omitempty"`
	// List of supported periods with domain renewal, in months
	RenewDomainPeriods []int32 `json:"renewDomainPeriods"`
	// The period in days in which a renewed domain may be deleted and a conditional refund can be claimed
	RenewGracePeriod *int32 `json:"renewGracePeriod,omitempty"`
	// Restrictions on the tech contact
	TechContacts *ContactRestrictions `json:"techContacts,omitempty"`
	// List of supported periods with domain transfer, in months
	TransferDomainPeriods []int32 `json:"transferDomainPeriods,omitempty"`
	// Whether or not the transfer process requires accepting of FOA
	TransferFOA bool `json:"transferFOA"`
	// The period in days in which a transferred domain may be deleted and a conditional refund can be claimed
	TransferGracePeriod *int32 `json:"transferGracePeriod,omitempty"`
	// Whether or not the transfer process requires an auth code
	TransferRequiresAuthcode bool `json:"transferRequiresAuthcode"`
	// Whether or not the transfer process supports an auth code
	TransferSupportsAuthcode bool `json:"transferSupportsAuthcode"`
	// If validation is required, the name of the required validation category
	ValidationCategory *string `json:"validationCategory,omitempty"`
	// Set if a zone check is performed by the registry, contains the url to the check form at the registry
	ZoneCheck *string `json:"zoneCheck,omitempty"`
	// The features available for the TLD
	FeaturesAvailable []TLDFeature `json:"featuresAvailable"`
	// The launch phases available for the TLD
	LaunchPhases []LaunchPhase `json:"launchPhases,omitempty"`
	// Material changes to registrant data require IRTP-C approval
	RegistrantChangeApprovalRequired bool `json:"registrantChangeApprovalRequired"`
	// The domain will be locked for transfer after registrant change
	RegistrantChangeTransferLock bool `json:"registrantChangeTransferLock"`
	// Applicable jurisdiction for registrations
	Jurisdiction *string `json:"jurisdiction,omitempty"`
	// Link to registry terms of service applicable to registrations
	TermsOfService *string `json:"termsOfService,omitempty"`
	// Link to registry privacy policy applicable to registrations
	PrivacyPolicy *string `json:"privacyPolicy,omitempty"`
	// Indication of the data publicly exposed over whois, port 43 and web
	WhoisExposure WhoisExposure `json:"whoisExposure"`
	// Categorization specific to GDPR compliance
	GDPRCategory GDPRCategory `json:"gdprCategory"`
	// Notice that must be shown to the registrant during registration
	RegistrationNotice *string `json:"registrationNotice,omitempty"`
	// Type of premium support the TLD offers
	PremiumSupport PremiumSupport `json:"premiumSupport"`
	// Indicates if the restore fee of a domain includes the renewal fee, or this is charged separately when necessary
	RestoreIncludesRenew bool `json:"restoreIncludesRenew"`
	// Indicates if a renewal is charged when a transfer is initiated
	RenewalOnTransfer RenewalOnTransfer `json:"renewalOnTransfer"`
	// When registrant change requires approval, indicates the allowed designated agent type. When the type is "BOTH", you can also use only "OLD" or "NEW"
	AllowDesignatedAgent *ApprovalType `json:"allowDesignatedAgent,omitempty"`
	// Indicates whether RTR sends WDRP notification emails for this TLD
	SendWDRPNotifications *bool `json:"sendWdrpNotifications,omitempty"`
	// Indicates whether RTR sends ERRP notification emails for this TLD
	SendERRPNotifications *bool `json:"sendErrpNotifications,omitempty"`
	// How long a domain is locked after a transfer, in days
	TransferLockDays *int32 `json:"transferLockDays,omitempty"`
}

type _TldMetadata TLDMetadata

// NewTLDMetadata returns a TLDMetadata with the properties the api requires, and no
// other: a property left unset is not sent.
func NewTLDMetadata(adjustableAuthCode bool, autoRenewDomainPeriods []int32, createDomainPeriods []int32, creationRequiresPreValidation bool, customAuthcodeSupport bool, renewDomainPeriods []int32, transferFOA bool, transferRequiresAuthcode bool, transferSupportsAuthcode bool, featuresAvailable []TLDFeature, registrantChangeApprovalRequired bool, registrantChangeTransferLock bool, whoisExposure WhoisExposure, gdprCategory GDPRCategory, premiumSupport PremiumSupport, restoreIncludesRenew bool, renewalOnTransfer RenewalOnTransfer) *TLDMetadata {
	this := TLDMetadata{}
	this.AdjustableAuthCode = adjustableAuthCode
	this.AutoRenewDomainPeriods = autoRenewDomainPeriods
	this.CreateDomainPeriods = createDomainPeriods
	this.CreationRequiresPreValidation = creationRequiresPreValidation
	this.CustomAuthcodeSupport = customAuthcodeSupport
	this.RenewDomainPeriods = renewDomainPeriods
	this.TransferFOA = transferFOA
	this.TransferRequiresAuthcode = transferRequiresAuthcode
	this.TransferSupportsAuthcode = transferSupportsAuthcode
	this.FeaturesAvailable = featuresAvailable
	this.RegistrantChangeApprovalRequired = registrantChangeApprovalRequired
	this.RegistrantChangeTransferLock = registrantChangeTransferLock
	this.WhoisExposure = whoisExposure
	this.GDPRCategory = gdprCategory
	this.PremiumSupport = premiumSupport
	this.RestoreIncludesRenew = restoreIncludesRenew
	this.RenewalOnTransfer = renewalOnTransfer
	return &this
}

// GetAddGracePeriod returns the AddGracePeriod field value if set, zero value otherwise.
func (o *TLDMetadata) GetAddGracePeriod() int32 {
	if o == nil || isNil(o.AddGracePeriod) {
		var ret int32
		return ret
	}
	return *o.AddGracePeriod
}

// GetAdjustableAuthCode returns the AdjustableAuthCode field value
func (o *TLDMetadata) GetAdjustableAuthCode() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.AdjustableAuthCode
}

// GetAdminContacts returns the AdminContacts field value if set, zero value otherwise.
func (o *TLDMetadata) GetAdminContacts() ContactRestrictions {
	if o == nil || isNil(o.AdminContacts) {
		var ret ContactRestrictions
		return ret
	}
	return *o.AdminContacts
}

// GetAllowedDNSSECAlgorithms returns the AllowedDNSSECAlgorithms field value if set, zero value otherwise.
func (o *TLDMetadata) GetAllowedDNSSECAlgorithms() []int32 {
	if o == nil || isNil(o.AllowedDNSSECAlgorithms) {
		var ret []int32
		return ret
	}
	return o.AllowedDNSSECAlgorithms
}

// GetAllowedDNSSECRecords returns the AllowedDNSSECRecords field value if set, zero value otherwise.
func (o *TLDMetadata) GetAllowedDNSSECRecords() int32 {
	if o == nil || isNil(o.AllowedDNSSECRecords) {
		var ret int32
		return ret
	}
	return *o.AllowedDNSSECRecords
}

// GetAutoRenewDomainPeriods returns the AutoRenewDomainPeriods field value
func (o *TLDMetadata) GetAutoRenewDomainPeriods() []int32 {
	if o == nil {
		var ret []int32
		return ret
	}

	return o.AutoRenewDomainPeriods
}

// GetAutoRenewGracePeriod returns the AutoRenewGracePeriod field value if set, zero value otherwise.
func (o *TLDMetadata) GetAutoRenewGracePeriod() int32 {
	if o == nil || isNil(o.AutoRenewGracePeriod) {
		var ret int32
		return ret
	}
	return *o.AutoRenewGracePeriod
}

// GetBillingContacts returns the BillingContacts field value if set, zero value otherwise.
func (o *TLDMetadata) GetBillingContacts() ContactRestrictions {
	if o == nil || isNil(o.BillingContacts) {
		var ret ContactRestrictions
		return ret
	}
	return *o.BillingContacts
}

// GetContactProperties returns the ContactProperties field value if set, zero value otherwise.
func (o *TLDMetadata) GetContactProperties() []MetadataProperty {
	if o == nil || isNil(o.ContactProperties) {
		var ret []MetadataProperty
		return ret
	}
	return o.ContactProperties
}

// GetCreateDomainPeriods returns the CreateDomainPeriods field value
func (o *TLDMetadata) GetCreateDomainPeriods() []int32 {
	if o == nil {
		var ret []int32
		return ret
	}

	return o.CreateDomainPeriods
}

// GetCreationRequiresPreValidation returns the CreationRequiresPreValidation field value
func (o *TLDMetadata) GetCreationRequiresPreValidation() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.CreationRequiresPreValidation
}

// GetVerificationRequirements returns the VerificationRequirements field value if set, zero value otherwise.
func (o *TLDMetadata) GetVerificationRequirements() []VerificationRequirement {
	if o == nil || isNil(o.VerificationRequirements) {
		var ret []VerificationRequirement
		return ret
	}
	return o.VerificationRequirements
}

// GetCustomAuthcodeSupport returns the CustomAuthcodeSupport field value
func (o *TLDMetadata) GetCustomAuthcodeSupport() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.CustomAuthcodeSupport
}

// GetDomainSyntax returns the DomainSyntax field value if set, zero value otherwise.
func (o *TLDMetadata) GetDomainSyntax() DomainSyntax {
	if o == nil || isNil(o.DomainSyntax) {
		var ret DomainSyntax
		return ret
	}
	return *o.DomainSyntax
}

// GetExpiryDateOffset returns the ExpiryDateOffset field value if set, zero value otherwise.
func (o *TLDMetadata) GetExpiryDateOffset() int32 {
	if o == nil || isNil(o.ExpiryDateOffset) {
		var ret int32
		return ret
	}
	return *o.ExpiryDateOffset
}

// GetNameservers returns the Nameservers field value if set, zero value otherwise.
func (o *TLDMetadata) GetNameservers() NameserverRestrictions {
	if o == nil || isNil(o.Nameservers) {
		var ret NameserverRestrictions
		return ret
	}
	return *o.Nameservers
}

// GetHosts returns the Hosts field value if set, zero value otherwise.
func (o *TLDMetadata) GetHosts() HostRestrictionsResponse {
	if o == nil || isNil(o.Hosts) {
		var ret HostRestrictionsResponse
		return ret
	}
	return *o.Hosts
}

// GetPendingDeletePeriod returns the PendingDeletePeriod field value if set, zero value otherwise.
func (o *TLDMetadata) GetPendingDeletePeriod() int32 {
	if o == nil || isNil(o.PendingDeletePeriod) {
		var ret int32
		return ret
	}
	return *o.PendingDeletePeriod
}

// GetPossibleClientDomainStatuses returns the PossibleClientDomainStatuses field value if set, zero value otherwise.
func (o *TLDMetadata) GetPossibleClientDomainStatuses() []DomainStatus {
	if o == nil || isNil(o.PossibleClientDomainStatuses) {
		var ret []DomainStatus
		return ret
	}
	return o.PossibleClientDomainStatuses
}

// GetRedemptionPeriod returns the RedemptionPeriod field value if set, zero value otherwise.
func (o *TLDMetadata) GetRedemptionPeriod() int32 {
	if o == nil || isNil(o.RedemptionPeriod) {
		var ret int32
		return ret
	}
	return *o.RedemptionPeriod
}

// GetRegistrant returns the Registrant field value if set, zero value otherwise.
func (o *TLDMetadata) GetRegistrant() RegistrantRestrictions {
	if o == nil || isNil(o.Registrant) {
		var ret RegistrantRestrictions
		return ret
	}
	return *o.Registrant
}

// GetRenewDomainPeriods returns the RenewDomainPeriods field value
func (o *TLDMetadata) GetRenewDomainPeriods() []int32 {
	if o == nil {
		var ret []int32
		return ret
	}

	return o.RenewDomainPeriods
}

// GetRenewGracePeriod returns the RenewGracePeriod field value if set, zero value otherwise.
func (o *TLDMetadata) GetRenewGracePeriod() int32 {
	if o == nil || isNil(o.RenewGracePeriod) {
		var ret int32
		return ret
	}
	return *o.RenewGracePeriod
}

// GetTechContacts returns the TechContacts field value if set, zero value otherwise.
func (o *TLDMetadata) GetTechContacts() ContactRestrictions {
	if o == nil || isNil(o.TechContacts) {
		var ret ContactRestrictions
		return ret
	}
	return *o.TechContacts
}

// GetTransferDomainPeriods returns the TransferDomainPeriods field value if set, zero value otherwise.
func (o *TLDMetadata) GetTransferDomainPeriods() []int32 {
	if o == nil || isNil(o.TransferDomainPeriods) {
		var ret []int32
		return ret
	}
	return o.TransferDomainPeriods
}

// GetTransferFOA returns the TransferFOA field value
func (o *TLDMetadata) GetTransferFOA() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.TransferFOA
}

// GetTransferGracePeriod returns the TransferGracePeriod field value if set, zero value otherwise.
func (o *TLDMetadata) GetTransferGracePeriod() int32 {
	if o == nil || isNil(o.TransferGracePeriod) {
		var ret int32
		return ret
	}
	return *o.TransferGracePeriod
}

// GetTransferRequiresAuthcode returns the TransferRequiresAuthcode field value
func (o *TLDMetadata) GetTransferRequiresAuthcode() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.TransferRequiresAuthcode
}

// GetTransferSupportsAuthcode returns the TransferSupportsAuthcode field value
func (o *TLDMetadata) GetTransferSupportsAuthcode() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.TransferSupportsAuthcode
}

// GetValidationCategory returns the ValidationCategory field value if set, zero value otherwise.
func (o *TLDMetadata) GetValidationCategory() string {
	if o == nil || isNil(o.ValidationCategory) {
		var ret string
		return ret
	}
	return *o.ValidationCategory
}

// GetZoneCheck returns the ZoneCheck field value if set, zero value otherwise.
func (o *TLDMetadata) GetZoneCheck() string {
	if o == nil || isNil(o.ZoneCheck) {
		var ret string
		return ret
	}
	return *o.ZoneCheck
}

// GetFeaturesAvailable returns the FeaturesAvailable field value
func (o *TLDMetadata) GetFeaturesAvailable() []TLDFeature {
	if o == nil {
		var ret []TLDFeature
		return ret
	}

	return o.FeaturesAvailable
}

// GetLaunchPhases returns the LaunchPhases field value if set, zero value otherwise.
func (o *TLDMetadata) GetLaunchPhases() []LaunchPhase {
	if o == nil || isNil(o.LaunchPhases) {
		var ret []LaunchPhase
		return ret
	}
	return o.LaunchPhases
}

// GetRegistrantChangeApprovalRequired returns the RegistrantChangeApprovalRequired field value
func (o *TLDMetadata) GetRegistrantChangeApprovalRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.RegistrantChangeApprovalRequired
}

// GetRegistrantChangeTransferLock returns the RegistrantChangeTransferLock field value
func (o *TLDMetadata) GetRegistrantChangeTransferLock() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.RegistrantChangeTransferLock
}

// GetJurisdiction returns the Jurisdiction field value if set, zero value otherwise.
func (o *TLDMetadata) GetJurisdiction() string {
	if o == nil || isNil(o.Jurisdiction) {
		var ret string
		return ret
	}
	return *o.Jurisdiction
}

// GetTermsOfService returns the TermsOfService field value if set, zero value otherwise.
func (o *TLDMetadata) GetTermsOfService() string {
	if o == nil || isNil(o.TermsOfService) {
		var ret string
		return ret
	}
	return *o.TermsOfService
}

// GetPrivacyPolicy returns the PrivacyPolicy field value if set, zero value otherwise.
func (o *TLDMetadata) GetPrivacyPolicy() string {
	if o == nil || isNil(o.PrivacyPolicy) {
		var ret string
		return ret
	}
	return *o.PrivacyPolicy
}

// GetWhoisExposure returns the WhoisExposure field value
func (o *TLDMetadata) GetWhoisExposure() WhoisExposure {
	if o == nil {
		var ret WhoisExposure
		return ret
	}

	return o.WhoisExposure
}

// GetGDPRCategory returns the GDPRCategory field value
func (o *TLDMetadata) GetGDPRCategory() GDPRCategory {
	if o == nil {
		var ret GDPRCategory
		return ret
	}

	return o.GDPRCategory
}

// GetRegistrationNotice returns the RegistrationNotice field value if set, zero value otherwise.
func (o *TLDMetadata) GetRegistrationNotice() string {
	if o == nil || isNil(o.RegistrationNotice) {
		var ret string
		return ret
	}
	return *o.RegistrationNotice
}

// GetPremiumSupport returns the PremiumSupport field value
func (o *TLDMetadata) GetPremiumSupport() PremiumSupport {
	if o == nil {
		var ret PremiumSupport
		return ret
	}

	return o.PremiumSupport
}

// GetRestoreIncludesRenew returns the RestoreIncludesRenew field value
func (o *TLDMetadata) GetRestoreIncludesRenew() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.RestoreIncludesRenew
}

// GetRenewalOnTransfer returns the RenewalOnTransfer field value
func (o *TLDMetadata) GetRenewalOnTransfer() RenewalOnTransfer {
	if o == nil {
		var ret RenewalOnTransfer
		return ret
	}

	return o.RenewalOnTransfer
}

// GetAllowDesignatedAgent returns the AllowDesignatedAgent field value if set, zero value otherwise.
func (o *TLDMetadata) GetAllowDesignatedAgent() ApprovalType {
	if o == nil || isNil(o.AllowDesignatedAgent) {
		var ret ApprovalType
		return ret
	}
	return *o.AllowDesignatedAgent
}

// GetSendWDRPNotifications returns the SendWDRPNotifications field value if set, zero value otherwise.
func (o *TLDMetadata) GetSendWDRPNotifications() bool {
	if o == nil || isNil(o.SendWDRPNotifications) {
		var ret bool
		return ret
	}
	return *o.SendWDRPNotifications
}

// GetSendERRPNotifications returns the SendERRPNotifications field value if set, zero value otherwise.
func (o *TLDMetadata) GetSendERRPNotifications() bool {
	if o == nil || isNil(o.SendERRPNotifications) {
		var ret bool
		return ret
	}
	return *o.SendERRPNotifications
}

// GetTransferLockDays returns the TransferLockDays field value if set, zero value otherwise.
func (o *TLDMetadata) GetTransferLockDays() int32 {
	if o == nil || isNil(o.TransferLockDays) {
		var ret int32
		return ret
	}
	return *o.TransferLockDays
}

func (o TLDMetadata) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TLDMetadata) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.AddGracePeriod) {
		toSerialize["addGracePeriod"] = o.AddGracePeriod
	}
	toSerialize["adjustableAuthCode"] = o.AdjustableAuthCode
	if !isNil(o.AdminContacts) {
		toSerialize["adminContacts"] = o.AdminContacts
	}
	if !isNil(o.AllowedDNSSECAlgorithms) {
		toSerialize["allowedDnssecAlgorithms"] = o.AllowedDNSSECAlgorithms
	}
	if !isNil(o.AllowedDNSSECRecords) {
		toSerialize["allowedDnssecRecords"] = o.AllowedDNSSECRecords
	}
	toSerialize["autoRenewDomainPeriods"] = o.AutoRenewDomainPeriods
	if !isNil(o.AutoRenewGracePeriod) {
		toSerialize["autoRenewGracePeriod"] = o.AutoRenewGracePeriod
	}
	if !isNil(o.BillingContacts) {
		toSerialize["billingContacts"] = o.BillingContacts
	}
	if !isNil(o.ContactProperties) {
		toSerialize["contactProperties"] = o.ContactProperties
	}
	toSerialize["createDomainPeriods"] = o.CreateDomainPeriods
	toSerialize["creationRequiresPreValidation"] = o.CreationRequiresPreValidation
	if !isNil(o.VerificationRequirements) {
		toSerialize["verificationRequirements"] = o.VerificationRequirements
	}
	toSerialize["customAuthcodeSupport"] = o.CustomAuthcodeSupport
	if !isNil(o.DomainSyntax) {
		toSerialize["domainSyntax"] = o.DomainSyntax
	}
	if !isNil(o.ExpiryDateOffset) {
		toSerialize["expiryDateOffset"] = o.ExpiryDateOffset
	}
	if !isNil(o.Nameservers) {
		toSerialize["nameservers"] = o.Nameservers
	}
	if !isNil(o.Hosts) {
		toSerialize["hosts"] = o.Hosts
	}
	if !isNil(o.PendingDeletePeriod) {
		toSerialize["pendingDeletePeriod"] = o.PendingDeletePeriod
	}
	if !isNil(o.PossibleClientDomainStatuses) {
		toSerialize["possibleClientDomainStatuses"] = o.PossibleClientDomainStatuses
	}
	if !isNil(o.RedemptionPeriod) {
		toSerialize["redemptionPeriod"] = o.RedemptionPeriod
	}
	if !isNil(o.Registrant) {
		toSerialize["registrant"] = o.Registrant
	}
	toSerialize["renewDomainPeriods"] = o.RenewDomainPeriods
	if !isNil(o.RenewGracePeriod) {
		toSerialize["renewGracePeriod"] = o.RenewGracePeriod
	}
	if !isNil(o.TechContacts) {
		toSerialize["techContacts"] = o.TechContacts
	}
	if !isNil(o.TransferDomainPeriods) {
		toSerialize["transferDomainPeriods"] = o.TransferDomainPeriods
	}
	toSerialize["transferFOA"] = o.TransferFOA
	if !isNil(o.TransferGracePeriod) {
		toSerialize["transferGracePeriod"] = o.TransferGracePeriod
	}
	toSerialize["transferRequiresAuthcode"] = o.TransferRequiresAuthcode
	toSerialize["transferSupportsAuthcode"] = o.TransferSupportsAuthcode
	if !isNil(o.ValidationCategory) {
		toSerialize["validationCategory"] = o.ValidationCategory
	}
	if !isNil(o.ZoneCheck) {
		toSerialize["zoneCheck"] = o.ZoneCheck
	}
	toSerialize["featuresAvailable"] = o.FeaturesAvailable
	if !isNil(o.LaunchPhases) {
		toSerialize["launchPhases"] = o.LaunchPhases
	}
	toSerialize["registrantChangeApprovalRequired"] = o.RegistrantChangeApprovalRequired
	toSerialize["registrantChangeTransferLock"] = o.RegistrantChangeTransferLock
	if !isNil(o.Jurisdiction) {
		toSerialize["jurisdiction"] = o.Jurisdiction
	}
	if !isNil(o.TermsOfService) {
		toSerialize["termsOfService"] = o.TermsOfService
	}
	if !isNil(o.PrivacyPolicy) {
		toSerialize["privacyPolicy"] = o.PrivacyPolicy
	}
	toSerialize["whoisExposure"] = o.WhoisExposure
	toSerialize["gdprCategory"] = o.GDPRCategory
	if !isNil(o.RegistrationNotice) {
		toSerialize["registrationNotice"] = o.RegistrationNotice
	}
	toSerialize["premiumSupport"] = o.PremiumSupport
	toSerialize["restoreIncludesRenew"] = o.RestoreIncludesRenew
	toSerialize["renewalOnTransfer"] = o.RenewalOnTransfer
	if !isNil(o.AllowDesignatedAgent) {
		toSerialize["allowDesignatedAgent"] = o.AllowDesignatedAgent
	}
	if !isNil(o.SendWDRPNotifications) {
		toSerialize["sendWdrpNotifications"] = o.SendWDRPNotifications
	}
	if !isNil(o.SendERRPNotifications) {
		toSerialize["sendErrpNotifications"] = o.SendERRPNotifications
	}
	if !isNil(o.TransferLockDays) {
		toSerialize["transferLockDays"] = o.TransferLockDays
	}
	return toSerialize, nil
}

func (o *TLDMetadata) UnmarshalJSON(data []byte) (err error) {
	varTldMetadata := _TldMetadata{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varTldMetadata)

	if err != nil {
		return err
	}

	*o = TLDMetadata(varTldMetadata)

	return err
}
