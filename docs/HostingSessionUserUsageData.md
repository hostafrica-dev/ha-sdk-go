# HostingSessionUserUsageData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DbQuotaBytes** | Pointer to **int64** |  | [optional] 
**EmailDeliveries** | Pointer to **int32** |  | [optional] 
**EmailDeliveriesIncoming** | Pointer to **int32** |  | [optional] 
**EmailDeliveriesOutgoing** | Pointer to **int32** |  | [optional] 
**EmailQuotaBytes** | Pointer to **int64** |  | [optional] 
**OtherQuotaBytes** | Pointer to **int64** |  | [optional] 
**QuotaWithoutSystemBytes** | Pointer to **int64** |  | [optional] 
**Autoresponders** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**BandwidthBytes** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**DomainPointers** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**Domains** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**EmailAccounts** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**EmailForwarders** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**FtpAccounts** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**Inode** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**MailingLists** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**MySqlDatabases** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**QuotaBytes** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 
**Subdomains** | Pointer to [**HostingResourceUsage**](HostingResourceUsage.md) |  | [optional] 

## Methods

### NewHostingSessionUserUsageData

`func NewHostingSessionUserUsageData() *HostingSessionUserUsageData`

NewHostingSessionUserUsageData instantiates a new HostingSessionUserUsageData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSessionUserUsageDataWithDefaults

`func NewHostingSessionUserUsageDataWithDefaults() *HostingSessionUserUsageData`

NewHostingSessionUserUsageDataWithDefaults instantiates a new HostingSessionUserUsageData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDbQuotaBytes

`func (o *HostingSessionUserUsageData) GetDbQuotaBytes() int64`

GetDbQuotaBytes returns the DbQuotaBytes field if non-nil, zero value otherwise.

### GetDbQuotaBytesOk

`func (o *HostingSessionUserUsageData) GetDbQuotaBytesOk() (*int64, bool)`

GetDbQuotaBytesOk returns a tuple with the DbQuotaBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbQuotaBytes

`func (o *HostingSessionUserUsageData) SetDbQuotaBytes(v int64)`

SetDbQuotaBytes sets DbQuotaBytes field to given value.

### HasDbQuotaBytes

`func (o *HostingSessionUserUsageData) HasDbQuotaBytes() bool`

HasDbQuotaBytes returns a boolean if a field has been set.

### GetEmailDeliveries

`func (o *HostingSessionUserUsageData) GetEmailDeliveries() int32`

GetEmailDeliveries returns the EmailDeliveries field if non-nil, zero value otherwise.

### GetEmailDeliveriesOk

`func (o *HostingSessionUserUsageData) GetEmailDeliveriesOk() (*int32, bool)`

GetEmailDeliveriesOk returns a tuple with the EmailDeliveries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailDeliveries

`func (o *HostingSessionUserUsageData) SetEmailDeliveries(v int32)`

SetEmailDeliveries sets EmailDeliveries field to given value.

### HasEmailDeliveries

`func (o *HostingSessionUserUsageData) HasEmailDeliveries() bool`

HasEmailDeliveries returns a boolean if a field has been set.

### GetEmailDeliveriesIncoming

`func (o *HostingSessionUserUsageData) GetEmailDeliveriesIncoming() int32`

GetEmailDeliveriesIncoming returns the EmailDeliveriesIncoming field if non-nil, zero value otherwise.

### GetEmailDeliveriesIncomingOk

`func (o *HostingSessionUserUsageData) GetEmailDeliveriesIncomingOk() (*int32, bool)`

GetEmailDeliveriesIncomingOk returns a tuple with the EmailDeliveriesIncoming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailDeliveriesIncoming

`func (o *HostingSessionUserUsageData) SetEmailDeliveriesIncoming(v int32)`

SetEmailDeliveriesIncoming sets EmailDeliveriesIncoming field to given value.

### HasEmailDeliveriesIncoming

`func (o *HostingSessionUserUsageData) HasEmailDeliveriesIncoming() bool`

HasEmailDeliveriesIncoming returns a boolean if a field has been set.

### GetEmailDeliveriesOutgoing

`func (o *HostingSessionUserUsageData) GetEmailDeliveriesOutgoing() int32`

GetEmailDeliveriesOutgoing returns the EmailDeliveriesOutgoing field if non-nil, zero value otherwise.

### GetEmailDeliveriesOutgoingOk

`func (o *HostingSessionUserUsageData) GetEmailDeliveriesOutgoingOk() (*int32, bool)`

GetEmailDeliveriesOutgoingOk returns a tuple with the EmailDeliveriesOutgoing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailDeliveriesOutgoing

`func (o *HostingSessionUserUsageData) SetEmailDeliveriesOutgoing(v int32)`

SetEmailDeliveriesOutgoing sets EmailDeliveriesOutgoing field to given value.

### HasEmailDeliveriesOutgoing

`func (o *HostingSessionUserUsageData) HasEmailDeliveriesOutgoing() bool`

HasEmailDeliveriesOutgoing returns a boolean if a field has been set.

### GetEmailQuotaBytes

`func (o *HostingSessionUserUsageData) GetEmailQuotaBytes() int64`

GetEmailQuotaBytes returns the EmailQuotaBytes field if non-nil, zero value otherwise.

### GetEmailQuotaBytesOk

`func (o *HostingSessionUserUsageData) GetEmailQuotaBytesOk() (*int64, bool)`

GetEmailQuotaBytesOk returns a tuple with the EmailQuotaBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailQuotaBytes

`func (o *HostingSessionUserUsageData) SetEmailQuotaBytes(v int64)`

SetEmailQuotaBytes sets EmailQuotaBytes field to given value.

### HasEmailQuotaBytes

`func (o *HostingSessionUserUsageData) HasEmailQuotaBytes() bool`

HasEmailQuotaBytes returns a boolean if a field has been set.

### GetOtherQuotaBytes

`func (o *HostingSessionUserUsageData) GetOtherQuotaBytes() int64`

GetOtherQuotaBytes returns the OtherQuotaBytes field if non-nil, zero value otherwise.

### GetOtherQuotaBytesOk

`func (o *HostingSessionUserUsageData) GetOtherQuotaBytesOk() (*int64, bool)`

GetOtherQuotaBytesOk returns a tuple with the OtherQuotaBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherQuotaBytes

`func (o *HostingSessionUserUsageData) SetOtherQuotaBytes(v int64)`

SetOtherQuotaBytes sets OtherQuotaBytes field to given value.

### HasOtherQuotaBytes

`func (o *HostingSessionUserUsageData) HasOtherQuotaBytes() bool`

HasOtherQuotaBytes returns a boolean if a field has been set.

### GetQuotaWithoutSystemBytes

`func (o *HostingSessionUserUsageData) GetQuotaWithoutSystemBytes() int64`

GetQuotaWithoutSystemBytes returns the QuotaWithoutSystemBytes field if non-nil, zero value otherwise.

### GetQuotaWithoutSystemBytesOk

`func (o *HostingSessionUserUsageData) GetQuotaWithoutSystemBytesOk() (*int64, bool)`

GetQuotaWithoutSystemBytesOk returns a tuple with the QuotaWithoutSystemBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaWithoutSystemBytes

`func (o *HostingSessionUserUsageData) SetQuotaWithoutSystemBytes(v int64)`

SetQuotaWithoutSystemBytes sets QuotaWithoutSystemBytes field to given value.

### HasQuotaWithoutSystemBytes

`func (o *HostingSessionUserUsageData) HasQuotaWithoutSystemBytes() bool`

HasQuotaWithoutSystemBytes returns a boolean if a field has been set.

### GetAutoresponders

`func (o *HostingSessionUserUsageData) GetAutoresponders() HostingResourceUsage`

GetAutoresponders returns the Autoresponders field if non-nil, zero value otherwise.

### GetAutorespondersOk

`func (o *HostingSessionUserUsageData) GetAutorespondersOk() (*HostingResourceUsage, bool)`

GetAutorespondersOk returns a tuple with the Autoresponders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoresponders

`func (o *HostingSessionUserUsageData) SetAutoresponders(v HostingResourceUsage)`

SetAutoresponders sets Autoresponders field to given value.

### HasAutoresponders

`func (o *HostingSessionUserUsageData) HasAutoresponders() bool`

HasAutoresponders returns a boolean if a field has been set.

### GetBandwidthBytes

`func (o *HostingSessionUserUsageData) GetBandwidthBytes() HostingResourceUsage`

GetBandwidthBytes returns the BandwidthBytes field if non-nil, zero value otherwise.

### GetBandwidthBytesOk

`func (o *HostingSessionUserUsageData) GetBandwidthBytesOk() (*HostingResourceUsage, bool)`

GetBandwidthBytesOk returns a tuple with the BandwidthBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthBytes

`func (o *HostingSessionUserUsageData) SetBandwidthBytes(v HostingResourceUsage)`

SetBandwidthBytes sets BandwidthBytes field to given value.

### HasBandwidthBytes

`func (o *HostingSessionUserUsageData) HasBandwidthBytes() bool`

HasBandwidthBytes returns a boolean if a field has been set.

### GetDomainPointers

`func (o *HostingSessionUserUsageData) GetDomainPointers() HostingResourceUsage`

GetDomainPointers returns the DomainPointers field if non-nil, zero value otherwise.

### GetDomainPointersOk

`func (o *HostingSessionUserUsageData) GetDomainPointersOk() (*HostingResourceUsage, bool)`

GetDomainPointersOk returns a tuple with the DomainPointers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomainPointers

`func (o *HostingSessionUserUsageData) SetDomainPointers(v HostingResourceUsage)`

SetDomainPointers sets DomainPointers field to given value.

### HasDomainPointers

`func (o *HostingSessionUserUsageData) HasDomainPointers() bool`

HasDomainPointers returns a boolean if a field has been set.

### GetDomains

`func (o *HostingSessionUserUsageData) GetDomains() HostingResourceUsage`

GetDomains returns the Domains field if non-nil, zero value otherwise.

### GetDomainsOk

`func (o *HostingSessionUserUsageData) GetDomainsOk() (*HostingResourceUsage, bool)`

GetDomainsOk returns a tuple with the Domains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomains

`func (o *HostingSessionUserUsageData) SetDomains(v HostingResourceUsage)`

SetDomains sets Domains field to given value.

### HasDomains

`func (o *HostingSessionUserUsageData) HasDomains() bool`

HasDomains returns a boolean if a field has been set.

### GetEmailAccounts

`func (o *HostingSessionUserUsageData) GetEmailAccounts() HostingResourceUsage`

GetEmailAccounts returns the EmailAccounts field if non-nil, zero value otherwise.

### GetEmailAccountsOk

`func (o *HostingSessionUserUsageData) GetEmailAccountsOk() (*HostingResourceUsage, bool)`

GetEmailAccountsOk returns a tuple with the EmailAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailAccounts

`func (o *HostingSessionUserUsageData) SetEmailAccounts(v HostingResourceUsage)`

SetEmailAccounts sets EmailAccounts field to given value.

### HasEmailAccounts

`func (o *HostingSessionUserUsageData) HasEmailAccounts() bool`

HasEmailAccounts returns a boolean if a field has been set.

### GetEmailForwarders

`func (o *HostingSessionUserUsageData) GetEmailForwarders() HostingResourceUsage`

GetEmailForwarders returns the EmailForwarders field if non-nil, zero value otherwise.

### GetEmailForwardersOk

`func (o *HostingSessionUserUsageData) GetEmailForwardersOk() (*HostingResourceUsage, bool)`

GetEmailForwardersOk returns a tuple with the EmailForwarders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailForwarders

`func (o *HostingSessionUserUsageData) SetEmailForwarders(v HostingResourceUsage)`

SetEmailForwarders sets EmailForwarders field to given value.

### HasEmailForwarders

`func (o *HostingSessionUserUsageData) HasEmailForwarders() bool`

HasEmailForwarders returns a boolean if a field has been set.

### GetFtpAccounts

`func (o *HostingSessionUserUsageData) GetFtpAccounts() HostingResourceUsage`

GetFtpAccounts returns the FtpAccounts field if non-nil, zero value otherwise.

### GetFtpAccountsOk

`func (o *HostingSessionUserUsageData) GetFtpAccountsOk() (*HostingResourceUsage, bool)`

GetFtpAccountsOk returns a tuple with the FtpAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFtpAccounts

`func (o *HostingSessionUserUsageData) SetFtpAccounts(v HostingResourceUsage)`

SetFtpAccounts sets FtpAccounts field to given value.

### HasFtpAccounts

`func (o *HostingSessionUserUsageData) HasFtpAccounts() bool`

HasFtpAccounts returns a boolean if a field has been set.

### GetInode

`func (o *HostingSessionUserUsageData) GetInode() HostingResourceUsage`

GetInode returns the Inode field if non-nil, zero value otherwise.

### GetInodeOk

`func (o *HostingSessionUserUsageData) GetInodeOk() (*HostingResourceUsage, bool)`

GetInodeOk returns a tuple with the Inode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInode

`func (o *HostingSessionUserUsageData) SetInode(v HostingResourceUsage)`

SetInode sets Inode field to given value.

### HasInode

`func (o *HostingSessionUserUsageData) HasInode() bool`

HasInode returns a boolean if a field has been set.

### GetMailingLists

`func (o *HostingSessionUserUsageData) GetMailingLists() HostingResourceUsage`

GetMailingLists returns the MailingLists field if non-nil, zero value otherwise.

### GetMailingListsOk

`func (o *HostingSessionUserUsageData) GetMailingListsOk() (*HostingResourceUsage, bool)`

GetMailingListsOk returns a tuple with the MailingLists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailingLists

`func (o *HostingSessionUserUsageData) SetMailingLists(v HostingResourceUsage)`

SetMailingLists sets MailingLists field to given value.

### HasMailingLists

`func (o *HostingSessionUserUsageData) HasMailingLists() bool`

HasMailingLists returns a boolean if a field has been set.

### GetMySqlDatabases

`func (o *HostingSessionUserUsageData) GetMySqlDatabases() HostingResourceUsage`

GetMySqlDatabases returns the MySqlDatabases field if non-nil, zero value otherwise.

### GetMySqlDatabasesOk

`func (o *HostingSessionUserUsageData) GetMySqlDatabasesOk() (*HostingResourceUsage, bool)`

GetMySqlDatabasesOk returns a tuple with the MySqlDatabases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMySqlDatabases

`func (o *HostingSessionUserUsageData) SetMySqlDatabases(v HostingResourceUsage)`

SetMySqlDatabases sets MySqlDatabases field to given value.

### HasMySqlDatabases

`func (o *HostingSessionUserUsageData) HasMySqlDatabases() bool`

HasMySqlDatabases returns a boolean if a field has been set.

### GetQuotaBytes

`func (o *HostingSessionUserUsageData) GetQuotaBytes() HostingResourceUsage`

GetQuotaBytes returns the QuotaBytes field if non-nil, zero value otherwise.

### GetQuotaBytesOk

`func (o *HostingSessionUserUsageData) GetQuotaBytesOk() (*HostingResourceUsage, bool)`

GetQuotaBytesOk returns a tuple with the QuotaBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaBytes

`func (o *HostingSessionUserUsageData) SetQuotaBytes(v HostingResourceUsage)`

SetQuotaBytes sets QuotaBytes field to given value.

### HasQuotaBytes

`func (o *HostingSessionUserUsageData) HasQuotaBytes() bool`

HasQuotaBytes returns a boolean if a field has been set.

### GetSubdomains

`func (o *HostingSessionUserUsageData) GetSubdomains() HostingResourceUsage`

GetSubdomains returns the Subdomains field if non-nil, zero value otherwise.

### GetSubdomainsOk

`func (o *HostingSessionUserUsageData) GetSubdomainsOk() (*HostingResourceUsage, bool)`

GetSubdomainsOk returns a tuple with the Subdomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubdomains

`func (o *HostingSessionUserUsageData) SetSubdomains(v HostingResourceUsage)`

SetSubdomains sets Subdomains field to given value.

### HasSubdomains

`func (o *HostingSessionUserUsageData) HasSubdomains() bool`

HasSubdomains returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


