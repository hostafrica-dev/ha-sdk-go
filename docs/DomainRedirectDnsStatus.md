# DomainRedirectDnsStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ZoneMissing** | Pointer to **bool** | True when the domain has no DNS zone yet | [optional] 
**ZoneExists** | Pointer to **bool** | Passed through when upstream sends it. On get-redirect-details it is the complement of zone_missing. Omitted from add-redirect, which returns preflight fields only. | [optional] 
**HasARecord** | Pointer to **bool** | True when the names this redirect serves already point at the redirector. A fixed URL checks @ and www. A bare-to-www redirect (apex_to_www) checks @ only. A www-to-bare redirect checks www only. | [optional] 
**OverrideRequired** | Pointer to **bool** | True when conflicting @/www A records require override&#x3D;true on add-redirect | [optional] 
**UsesOurNameservers** | Pointer to **bool** | Advisory: true when the domain is delegated to HostAfrica nameservers | [optional] 
**HttpsReady** | Pointer to **bool** | True when authoritative DNS for the redirect names is ready for HTTPS. Omitted when no redirect is configured or upstream did not run preflight. | [optional] 
**PreflightCode** | Pointer to **string** | Preflight failure code when https_ready is false (e.g. dns_ns_unreachable). Omitted when ready or not applicable. | [optional] 
**PreflightName** | Pointer to **string** | Hostname that failed preflight. Omitted when none failed. | [optional] 
**ConflictingRecords** | Pointer to [**[]DomainRedirectConflictingRecord**](DomainRedirectConflictingRecord.md) | Conflicting A records that would be replaced when override&#x3D;true. Omitted when there are none. | [optional] 

## Methods

### NewDomainRedirectDnsStatus

`func NewDomainRedirectDnsStatus() *DomainRedirectDnsStatus`

NewDomainRedirectDnsStatus instantiates a new DomainRedirectDnsStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainRedirectDnsStatusWithDefaults

`func NewDomainRedirectDnsStatusWithDefaults() *DomainRedirectDnsStatus`

NewDomainRedirectDnsStatusWithDefaults instantiates a new DomainRedirectDnsStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetZoneMissing

`func (o *DomainRedirectDnsStatus) GetZoneMissing() bool`

GetZoneMissing returns the ZoneMissing field if non-nil, zero value otherwise.

### GetZoneMissingOk

`func (o *DomainRedirectDnsStatus) GetZoneMissingOk() (*bool, bool)`

GetZoneMissingOk returns a tuple with the ZoneMissing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZoneMissing

`func (o *DomainRedirectDnsStatus) SetZoneMissing(v bool)`

SetZoneMissing sets ZoneMissing field to given value.

### HasZoneMissing

`func (o *DomainRedirectDnsStatus) HasZoneMissing() bool`

HasZoneMissing returns a boolean if a field has been set.

### GetZoneExists

`func (o *DomainRedirectDnsStatus) GetZoneExists() bool`

GetZoneExists returns the ZoneExists field if non-nil, zero value otherwise.

### GetZoneExistsOk

`func (o *DomainRedirectDnsStatus) GetZoneExistsOk() (*bool, bool)`

GetZoneExistsOk returns a tuple with the ZoneExists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZoneExists

`func (o *DomainRedirectDnsStatus) SetZoneExists(v bool)`

SetZoneExists sets ZoneExists field to given value.

### HasZoneExists

`func (o *DomainRedirectDnsStatus) HasZoneExists() bool`

HasZoneExists returns a boolean if a field has been set.

### GetHasARecord

`func (o *DomainRedirectDnsStatus) GetHasARecord() bool`

GetHasARecord returns the HasARecord field if non-nil, zero value otherwise.

### GetHasARecordOk

`func (o *DomainRedirectDnsStatus) GetHasARecordOk() (*bool, bool)`

GetHasARecordOk returns a tuple with the HasARecord field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasARecord

`func (o *DomainRedirectDnsStatus) SetHasARecord(v bool)`

SetHasARecord sets HasARecord field to given value.

### HasHasARecord

`func (o *DomainRedirectDnsStatus) HasHasARecord() bool`

HasHasARecord returns a boolean if a field has been set.

### GetOverrideRequired

`func (o *DomainRedirectDnsStatus) GetOverrideRequired() bool`

GetOverrideRequired returns the OverrideRequired field if non-nil, zero value otherwise.

### GetOverrideRequiredOk

`func (o *DomainRedirectDnsStatus) GetOverrideRequiredOk() (*bool, bool)`

GetOverrideRequiredOk returns a tuple with the OverrideRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideRequired

`func (o *DomainRedirectDnsStatus) SetOverrideRequired(v bool)`

SetOverrideRequired sets OverrideRequired field to given value.

### HasOverrideRequired

`func (o *DomainRedirectDnsStatus) HasOverrideRequired() bool`

HasOverrideRequired returns a boolean if a field has been set.

### GetUsesOurNameservers

`func (o *DomainRedirectDnsStatus) GetUsesOurNameservers() bool`

GetUsesOurNameservers returns the UsesOurNameservers field if non-nil, zero value otherwise.

### GetUsesOurNameserversOk

`func (o *DomainRedirectDnsStatus) GetUsesOurNameserversOk() (*bool, bool)`

GetUsesOurNameserversOk returns a tuple with the UsesOurNameservers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsesOurNameservers

`func (o *DomainRedirectDnsStatus) SetUsesOurNameservers(v bool)`

SetUsesOurNameservers sets UsesOurNameservers field to given value.

### HasUsesOurNameservers

`func (o *DomainRedirectDnsStatus) HasUsesOurNameservers() bool`

HasUsesOurNameservers returns a boolean if a field has been set.

### GetHttpsReady

`func (o *DomainRedirectDnsStatus) GetHttpsReady() bool`

GetHttpsReady returns the HttpsReady field if non-nil, zero value otherwise.

### GetHttpsReadyOk

`func (o *DomainRedirectDnsStatus) GetHttpsReadyOk() (*bool, bool)`

GetHttpsReadyOk returns a tuple with the HttpsReady field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpsReady

`func (o *DomainRedirectDnsStatus) SetHttpsReady(v bool)`

SetHttpsReady sets HttpsReady field to given value.

### HasHttpsReady

`func (o *DomainRedirectDnsStatus) HasHttpsReady() bool`

HasHttpsReady returns a boolean if a field has been set.

### GetPreflightCode

`func (o *DomainRedirectDnsStatus) GetPreflightCode() string`

GetPreflightCode returns the PreflightCode field if non-nil, zero value otherwise.

### GetPreflightCodeOk

`func (o *DomainRedirectDnsStatus) GetPreflightCodeOk() (*string, bool)`

GetPreflightCodeOk returns a tuple with the PreflightCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreflightCode

`func (o *DomainRedirectDnsStatus) SetPreflightCode(v string)`

SetPreflightCode sets PreflightCode field to given value.

### HasPreflightCode

`func (o *DomainRedirectDnsStatus) HasPreflightCode() bool`

HasPreflightCode returns a boolean if a field has been set.

### GetPreflightName

`func (o *DomainRedirectDnsStatus) GetPreflightName() string`

GetPreflightName returns the PreflightName field if non-nil, zero value otherwise.

### GetPreflightNameOk

`func (o *DomainRedirectDnsStatus) GetPreflightNameOk() (*string, bool)`

GetPreflightNameOk returns a tuple with the PreflightName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreflightName

`func (o *DomainRedirectDnsStatus) SetPreflightName(v string)`

SetPreflightName sets PreflightName field to given value.

### HasPreflightName

`func (o *DomainRedirectDnsStatus) HasPreflightName() bool`

HasPreflightName returns a boolean if a field has been set.

### GetConflictingRecords

`func (o *DomainRedirectDnsStatus) GetConflictingRecords() []DomainRedirectConflictingRecord`

GetConflictingRecords returns the ConflictingRecords field if non-nil, zero value otherwise.

### GetConflictingRecordsOk

`func (o *DomainRedirectDnsStatus) GetConflictingRecordsOk() (*[]DomainRedirectConflictingRecord, bool)`

GetConflictingRecordsOk returns a tuple with the ConflictingRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConflictingRecords

`func (o *DomainRedirectDnsStatus) SetConflictingRecords(v []DomainRedirectConflictingRecord)`

SetConflictingRecords sets ConflictingRecords field to given value.

### HasConflictingRecords

`func (o *DomainRedirectDnsStatus) HasConflictingRecords() bool`

HasConflictingRecords returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


