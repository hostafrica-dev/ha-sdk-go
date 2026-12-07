# HostingSessionUserConfigData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**UserType** | Pointer to **string** |  | [optional] 
**Domain** | Pointer to **string** |  | [optional] 
**Domains** | Pointer to **[]string** | List of strings | [optional] 
**DateCreated** | Pointer to **string** |  | [optional] 
**Suspended** | Pointer to **bool** |  | [optional] 
**Account** | Pointer to **bool** |  | [optional] 
**Aftp** | Pointer to **bool** |  | [optional] 
**CatchAll** | Pointer to **bool** |  | [optional] 
**Cgi** | Pointer to **bool** |  | [optional] 
**Clamav** | Pointer to **bool** |  | [optional] 
**Cron** | Pointer to **bool** |  | [optional] 
**DnsControl** | Pointer to **bool** |  | [optional] 
**Git** | Pointer to **bool** |  | [optional] 
**LoginKeys** | Pointer to **bool** |  | [optional] 
**NginxUnit** | Pointer to **bool** |  | [optional] 
**Php** | Pointer to **bool** |  | [optional] 
**Redis** | Pointer to **bool** |  | [optional] 
**Spam** | Pointer to **bool** |  | [optional] 
**Ssh** | Pointer to **bool** |  | [optional] 
**Ssl** | Pointer to **bool** |  | [optional] 
**TwoStepAuth** | Pointer to **bool** |  | [optional] 
**TwoStepAuthReportFailures** | Pointer to **bool** |  | [optional] 
**Wordpress** | Pointer to **bool** |  | [optional] 
**AutorespondersLim** | Pointer to **int32** |  | [optional] 
**BandwidthLim** | Pointer to **int32** |  | [optional] 
**DomainPointersLim** | Pointer to **int32** |  | [optional] 
**DomainsLim** | Pointer to **int32** |  | [optional] 
**EmailAccountsLim** | Pointer to **int32** |  | [optional] 
**EmailForwardersLim** | Pointer to **int32** |  | [optional] 
**FtpAccountsLim** | Pointer to **int32** |  | [optional] 
**InodeLim** | Pointer to **int32** |  | [optional] 
**MailingListsLim** | Pointer to **int32** |  | [optional] 
**MySqlDatabasesLim** | Pointer to **int32** |  | [optional] 
**QuotaLim** | Pointer to **int32** |  | [optional] 
**SubdomainsLim** | Pointer to **int32** |  | [optional] 
**UsersLim** | Pointer to **int32** |  | [optional] 
**UsersManageDomains** | Pointer to **int32** |  | [optional] 

## Methods

### NewHostingSessionUserConfigData

`func NewHostingSessionUserConfigData() *HostingSessionUserConfigData`

NewHostingSessionUserConfigData instantiates a new HostingSessionUserConfigData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSessionUserConfigDataWithDefaults

`func NewHostingSessionUserConfigDataWithDefaults() *HostingSessionUserConfigData`

NewHostingSessionUserConfigDataWithDefaults instantiates a new HostingSessionUserConfigData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *HostingSessionUserConfigData) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *HostingSessionUserConfigData) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *HostingSessionUserConfigData) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *HostingSessionUserConfigData) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetName

`func (o *HostingSessionUserConfigData) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HostingSessionUserConfigData) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HostingSessionUserConfigData) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HostingSessionUserConfigData) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUserType

`func (o *HostingSessionUserConfigData) GetUserType() string`

GetUserType returns the UserType field if non-nil, zero value otherwise.

### GetUserTypeOk

`func (o *HostingSessionUserConfigData) GetUserTypeOk() (*string, bool)`

GetUserTypeOk returns a tuple with the UserType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserType

`func (o *HostingSessionUserConfigData) SetUserType(v string)`

SetUserType sets UserType field to given value.

### HasUserType

`func (o *HostingSessionUserConfigData) HasUserType() bool`

HasUserType returns a boolean if a field has been set.

### GetDomain

`func (o *HostingSessionUserConfigData) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingSessionUserConfigData) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingSessionUserConfigData) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *HostingSessionUserConfigData) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetDomains

`func (o *HostingSessionUserConfigData) GetDomains() []string`

GetDomains returns the Domains field if non-nil, zero value otherwise.

### GetDomainsOk

`func (o *HostingSessionUserConfigData) GetDomainsOk() (*[]string, bool)`

GetDomainsOk returns a tuple with the Domains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomains

`func (o *HostingSessionUserConfigData) SetDomains(v []string)`

SetDomains sets Domains field to given value.

### HasDomains

`func (o *HostingSessionUserConfigData) HasDomains() bool`

HasDomains returns a boolean if a field has been set.

### GetDateCreated

`func (o *HostingSessionUserConfigData) GetDateCreated() string`

GetDateCreated returns the DateCreated field if non-nil, zero value otherwise.

### GetDateCreatedOk

`func (o *HostingSessionUserConfigData) GetDateCreatedOk() (*string, bool)`

GetDateCreatedOk returns a tuple with the DateCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateCreated

`func (o *HostingSessionUserConfigData) SetDateCreated(v string)`

SetDateCreated sets DateCreated field to given value.

### HasDateCreated

`func (o *HostingSessionUserConfigData) HasDateCreated() bool`

HasDateCreated returns a boolean if a field has been set.

### GetSuspended

`func (o *HostingSessionUserConfigData) GetSuspended() bool`

GetSuspended returns the Suspended field if non-nil, zero value otherwise.

### GetSuspendedOk

`func (o *HostingSessionUserConfigData) GetSuspendedOk() (*bool, bool)`

GetSuspendedOk returns a tuple with the Suspended field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuspended

`func (o *HostingSessionUserConfigData) SetSuspended(v bool)`

SetSuspended sets Suspended field to given value.

### HasSuspended

`func (o *HostingSessionUserConfigData) HasSuspended() bool`

HasSuspended returns a boolean if a field has been set.

### GetAccount

`func (o *HostingSessionUserConfigData) GetAccount() bool`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *HostingSessionUserConfigData) GetAccountOk() (*bool, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *HostingSessionUserConfigData) SetAccount(v bool)`

SetAccount sets Account field to given value.

### HasAccount

`func (o *HostingSessionUserConfigData) HasAccount() bool`

HasAccount returns a boolean if a field has been set.

### GetAftp

`func (o *HostingSessionUserConfigData) GetAftp() bool`

GetAftp returns the Aftp field if non-nil, zero value otherwise.

### GetAftpOk

`func (o *HostingSessionUserConfigData) GetAftpOk() (*bool, bool)`

GetAftpOk returns a tuple with the Aftp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAftp

`func (o *HostingSessionUserConfigData) SetAftp(v bool)`

SetAftp sets Aftp field to given value.

### HasAftp

`func (o *HostingSessionUserConfigData) HasAftp() bool`

HasAftp returns a boolean if a field has been set.

### GetCatchAll

`func (o *HostingSessionUserConfigData) GetCatchAll() bool`

GetCatchAll returns the CatchAll field if non-nil, zero value otherwise.

### GetCatchAllOk

`func (o *HostingSessionUserConfigData) GetCatchAllOk() (*bool, bool)`

GetCatchAllOk returns a tuple with the CatchAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatchAll

`func (o *HostingSessionUserConfigData) SetCatchAll(v bool)`

SetCatchAll sets CatchAll field to given value.

### HasCatchAll

`func (o *HostingSessionUserConfigData) HasCatchAll() bool`

HasCatchAll returns a boolean if a field has been set.

### GetCgi

`func (o *HostingSessionUserConfigData) GetCgi() bool`

GetCgi returns the Cgi field if non-nil, zero value otherwise.

### GetCgiOk

`func (o *HostingSessionUserConfigData) GetCgiOk() (*bool, bool)`

GetCgiOk returns a tuple with the Cgi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCgi

`func (o *HostingSessionUserConfigData) SetCgi(v bool)`

SetCgi sets Cgi field to given value.

### HasCgi

`func (o *HostingSessionUserConfigData) HasCgi() bool`

HasCgi returns a boolean if a field has been set.

### GetClamav

`func (o *HostingSessionUserConfigData) GetClamav() bool`

GetClamav returns the Clamav field if non-nil, zero value otherwise.

### GetClamavOk

`func (o *HostingSessionUserConfigData) GetClamavOk() (*bool, bool)`

GetClamavOk returns a tuple with the Clamav field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClamav

`func (o *HostingSessionUserConfigData) SetClamav(v bool)`

SetClamav sets Clamav field to given value.

### HasClamav

`func (o *HostingSessionUserConfigData) HasClamav() bool`

HasClamav returns a boolean if a field has been set.

### GetCron

`func (o *HostingSessionUserConfigData) GetCron() bool`

GetCron returns the Cron field if non-nil, zero value otherwise.

### GetCronOk

`func (o *HostingSessionUserConfigData) GetCronOk() (*bool, bool)`

GetCronOk returns a tuple with the Cron field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCron

`func (o *HostingSessionUserConfigData) SetCron(v bool)`

SetCron sets Cron field to given value.

### HasCron

`func (o *HostingSessionUserConfigData) HasCron() bool`

HasCron returns a boolean if a field has been set.

### GetDnsControl

`func (o *HostingSessionUserConfigData) GetDnsControl() bool`

GetDnsControl returns the DnsControl field if non-nil, zero value otherwise.

### GetDnsControlOk

`func (o *HostingSessionUserConfigData) GetDnsControlOk() (*bool, bool)`

GetDnsControlOk returns a tuple with the DnsControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsControl

`func (o *HostingSessionUserConfigData) SetDnsControl(v bool)`

SetDnsControl sets DnsControl field to given value.

### HasDnsControl

`func (o *HostingSessionUserConfigData) HasDnsControl() bool`

HasDnsControl returns a boolean if a field has been set.

### GetGit

`func (o *HostingSessionUserConfigData) GetGit() bool`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *HostingSessionUserConfigData) GetGitOk() (*bool, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *HostingSessionUserConfigData) SetGit(v bool)`

SetGit sets Git field to given value.

### HasGit

`func (o *HostingSessionUserConfigData) HasGit() bool`

HasGit returns a boolean if a field has been set.

### GetLoginKeys

`func (o *HostingSessionUserConfigData) GetLoginKeys() bool`

GetLoginKeys returns the LoginKeys field if non-nil, zero value otherwise.

### GetLoginKeysOk

`func (o *HostingSessionUserConfigData) GetLoginKeysOk() (*bool, bool)`

GetLoginKeysOk returns a tuple with the LoginKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoginKeys

`func (o *HostingSessionUserConfigData) SetLoginKeys(v bool)`

SetLoginKeys sets LoginKeys field to given value.

### HasLoginKeys

`func (o *HostingSessionUserConfigData) HasLoginKeys() bool`

HasLoginKeys returns a boolean if a field has been set.

### GetNginxUnit

`func (o *HostingSessionUserConfigData) GetNginxUnit() bool`

GetNginxUnit returns the NginxUnit field if non-nil, zero value otherwise.

### GetNginxUnitOk

`func (o *HostingSessionUserConfigData) GetNginxUnitOk() (*bool, bool)`

GetNginxUnitOk returns a tuple with the NginxUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNginxUnit

`func (o *HostingSessionUserConfigData) SetNginxUnit(v bool)`

SetNginxUnit sets NginxUnit field to given value.

### HasNginxUnit

`func (o *HostingSessionUserConfigData) HasNginxUnit() bool`

HasNginxUnit returns a boolean if a field has been set.

### GetPhp

`func (o *HostingSessionUserConfigData) GetPhp() bool`

GetPhp returns the Php field if non-nil, zero value otherwise.

### GetPhpOk

`func (o *HostingSessionUserConfigData) GetPhpOk() (*bool, bool)`

GetPhpOk returns a tuple with the Php field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhp

`func (o *HostingSessionUserConfigData) SetPhp(v bool)`

SetPhp sets Php field to given value.

### HasPhp

`func (o *HostingSessionUserConfigData) HasPhp() bool`

HasPhp returns a boolean if a field has been set.

### GetRedis

`func (o *HostingSessionUserConfigData) GetRedis() bool`

GetRedis returns the Redis field if non-nil, zero value otherwise.

### GetRedisOk

`func (o *HostingSessionUserConfigData) GetRedisOk() (*bool, bool)`

GetRedisOk returns a tuple with the Redis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedis

`func (o *HostingSessionUserConfigData) SetRedis(v bool)`

SetRedis sets Redis field to given value.

### HasRedis

`func (o *HostingSessionUserConfigData) HasRedis() bool`

HasRedis returns a boolean if a field has been set.

### GetSpam

`func (o *HostingSessionUserConfigData) GetSpam() bool`

GetSpam returns the Spam field if non-nil, zero value otherwise.

### GetSpamOk

`func (o *HostingSessionUserConfigData) GetSpamOk() (*bool, bool)`

GetSpamOk returns a tuple with the Spam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpam

`func (o *HostingSessionUserConfigData) SetSpam(v bool)`

SetSpam sets Spam field to given value.

### HasSpam

`func (o *HostingSessionUserConfigData) HasSpam() bool`

HasSpam returns a boolean if a field has been set.

### GetSsh

`func (o *HostingSessionUserConfigData) GetSsh() bool`

GetSsh returns the Ssh field if non-nil, zero value otherwise.

### GetSshOk

`func (o *HostingSessionUserConfigData) GetSshOk() (*bool, bool)`

GetSshOk returns a tuple with the Ssh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsh

`func (o *HostingSessionUserConfigData) SetSsh(v bool)`

SetSsh sets Ssh field to given value.

### HasSsh

`func (o *HostingSessionUserConfigData) HasSsh() bool`

HasSsh returns a boolean if a field has been set.

### GetSsl

`func (o *HostingSessionUserConfigData) GetSsl() bool`

GetSsl returns the Ssl field if non-nil, zero value otherwise.

### GetSslOk

`func (o *HostingSessionUserConfigData) GetSslOk() (*bool, bool)`

GetSslOk returns a tuple with the Ssl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsl

`func (o *HostingSessionUserConfigData) SetSsl(v bool)`

SetSsl sets Ssl field to given value.

### HasSsl

`func (o *HostingSessionUserConfigData) HasSsl() bool`

HasSsl returns a boolean if a field has been set.

### GetTwoStepAuth

`func (o *HostingSessionUserConfigData) GetTwoStepAuth() bool`

GetTwoStepAuth returns the TwoStepAuth field if non-nil, zero value otherwise.

### GetTwoStepAuthOk

`func (o *HostingSessionUserConfigData) GetTwoStepAuthOk() (*bool, bool)`

GetTwoStepAuthOk returns a tuple with the TwoStepAuth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwoStepAuth

`func (o *HostingSessionUserConfigData) SetTwoStepAuth(v bool)`

SetTwoStepAuth sets TwoStepAuth field to given value.

### HasTwoStepAuth

`func (o *HostingSessionUserConfigData) HasTwoStepAuth() bool`

HasTwoStepAuth returns a boolean if a field has been set.

### GetTwoStepAuthReportFailures

`func (o *HostingSessionUserConfigData) GetTwoStepAuthReportFailures() bool`

GetTwoStepAuthReportFailures returns the TwoStepAuthReportFailures field if non-nil, zero value otherwise.

### GetTwoStepAuthReportFailuresOk

`func (o *HostingSessionUserConfigData) GetTwoStepAuthReportFailuresOk() (*bool, bool)`

GetTwoStepAuthReportFailuresOk returns a tuple with the TwoStepAuthReportFailures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwoStepAuthReportFailures

`func (o *HostingSessionUserConfigData) SetTwoStepAuthReportFailures(v bool)`

SetTwoStepAuthReportFailures sets TwoStepAuthReportFailures field to given value.

### HasTwoStepAuthReportFailures

`func (o *HostingSessionUserConfigData) HasTwoStepAuthReportFailures() bool`

HasTwoStepAuthReportFailures returns a boolean if a field has been set.

### GetWordpress

`func (o *HostingSessionUserConfigData) GetWordpress() bool`

GetWordpress returns the Wordpress field if non-nil, zero value otherwise.

### GetWordpressOk

`func (o *HostingSessionUserConfigData) GetWordpressOk() (*bool, bool)`

GetWordpressOk returns a tuple with the Wordpress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWordpress

`func (o *HostingSessionUserConfigData) SetWordpress(v bool)`

SetWordpress sets Wordpress field to given value.

### HasWordpress

`func (o *HostingSessionUserConfigData) HasWordpress() bool`

HasWordpress returns a boolean if a field has been set.

### GetAutorespondersLim

`func (o *HostingSessionUserConfigData) GetAutorespondersLim() int32`

GetAutorespondersLim returns the AutorespondersLim field if non-nil, zero value otherwise.

### GetAutorespondersLimOk

`func (o *HostingSessionUserConfigData) GetAutorespondersLimOk() (*int32, bool)`

GetAutorespondersLimOk returns a tuple with the AutorespondersLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutorespondersLim

`func (o *HostingSessionUserConfigData) SetAutorespondersLim(v int32)`

SetAutorespondersLim sets AutorespondersLim field to given value.

### HasAutorespondersLim

`func (o *HostingSessionUserConfigData) HasAutorespondersLim() bool`

HasAutorespondersLim returns a boolean if a field has been set.

### GetBandwidthLim

`func (o *HostingSessionUserConfigData) GetBandwidthLim() int32`

GetBandwidthLim returns the BandwidthLim field if non-nil, zero value otherwise.

### GetBandwidthLimOk

`func (o *HostingSessionUserConfigData) GetBandwidthLimOk() (*int32, bool)`

GetBandwidthLimOk returns a tuple with the BandwidthLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthLim

`func (o *HostingSessionUserConfigData) SetBandwidthLim(v int32)`

SetBandwidthLim sets BandwidthLim field to given value.

### HasBandwidthLim

`func (o *HostingSessionUserConfigData) HasBandwidthLim() bool`

HasBandwidthLim returns a boolean if a field has been set.

### GetDomainPointersLim

`func (o *HostingSessionUserConfigData) GetDomainPointersLim() int32`

GetDomainPointersLim returns the DomainPointersLim field if non-nil, zero value otherwise.

### GetDomainPointersLimOk

`func (o *HostingSessionUserConfigData) GetDomainPointersLimOk() (*int32, bool)`

GetDomainPointersLimOk returns a tuple with the DomainPointersLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomainPointersLim

`func (o *HostingSessionUserConfigData) SetDomainPointersLim(v int32)`

SetDomainPointersLim sets DomainPointersLim field to given value.

### HasDomainPointersLim

`func (o *HostingSessionUserConfigData) HasDomainPointersLim() bool`

HasDomainPointersLim returns a boolean if a field has been set.

### GetDomainsLim

`func (o *HostingSessionUserConfigData) GetDomainsLim() int32`

GetDomainsLim returns the DomainsLim field if non-nil, zero value otherwise.

### GetDomainsLimOk

`func (o *HostingSessionUserConfigData) GetDomainsLimOk() (*int32, bool)`

GetDomainsLimOk returns a tuple with the DomainsLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomainsLim

`func (o *HostingSessionUserConfigData) SetDomainsLim(v int32)`

SetDomainsLim sets DomainsLim field to given value.

### HasDomainsLim

`func (o *HostingSessionUserConfigData) HasDomainsLim() bool`

HasDomainsLim returns a boolean if a field has been set.

### GetEmailAccountsLim

`func (o *HostingSessionUserConfigData) GetEmailAccountsLim() int32`

GetEmailAccountsLim returns the EmailAccountsLim field if non-nil, zero value otherwise.

### GetEmailAccountsLimOk

`func (o *HostingSessionUserConfigData) GetEmailAccountsLimOk() (*int32, bool)`

GetEmailAccountsLimOk returns a tuple with the EmailAccountsLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailAccountsLim

`func (o *HostingSessionUserConfigData) SetEmailAccountsLim(v int32)`

SetEmailAccountsLim sets EmailAccountsLim field to given value.

### HasEmailAccountsLim

`func (o *HostingSessionUserConfigData) HasEmailAccountsLim() bool`

HasEmailAccountsLim returns a boolean if a field has been set.

### GetEmailForwardersLim

`func (o *HostingSessionUserConfigData) GetEmailForwardersLim() int32`

GetEmailForwardersLim returns the EmailForwardersLim field if non-nil, zero value otherwise.

### GetEmailForwardersLimOk

`func (o *HostingSessionUserConfigData) GetEmailForwardersLimOk() (*int32, bool)`

GetEmailForwardersLimOk returns a tuple with the EmailForwardersLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailForwardersLim

`func (o *HostingSessionUserConfigData) SetEmailForwardersLim(v int32)`

SetEmailForwardersLim sets EmailForwardersLim field to given value.

### HasEmailForwardersLim

`func (o *HostingSessionUserConfigData) HasEmailForwardersLim() bool`

HasEmailForwardersLim returns a boolean if a field has been set.

### GetFtpAccountsLim

`func (o *HostingSessionUserConfigData) GetFtpAccountsLim() int32`

GetFtpAccountsLim returns the FtpAccountsLim field if non-nil, zero value otherwise.

### GetFtpAccountsLimOk

`func (o *HostingSessionUserConfigData) GetFtpAccountsLimOk() (*int32, bool)`

GetFtpAccountsLimOk returns a tuple with the FtpAccountsLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFtpAccountsLim

`func (o *HostingSessionUserConfigData) SetFtpAccountsLim(v int32)`

SetFtpAccountsLim sets FtpAccountsLim field to given value.

### HasFtpAccountsLim

`func (o *HostingSessionUserConfigData) HasFtpAccountsLim() bool`

HasFtpAccountsLim returns a boolean if a field has been set.

### GetInodeLim

`func (o *HostingSessionUserConfigData) GetInodeLim() int32`

GetInodeLim returns the InodeLim field if non-nil, zero value otherwise.

### GetInodeLimOk

`func (o *HostingSessionUserConfigData) GetInodeLimOk() (*int32, bool)`

GetInodeLimOk returns a tuple with the InodeLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInodeLim

`func (o *HostingSessionUserConfigData) SetInodeLim(v int32)`

SetInodeLim sets InodeLim field to given value.

### HasInodeLim

`func (o *HostingSessionUserConfigData) HasInodeLim() bool`

HasInodeLim returns a boolean if a field has been set.

### GetMailingListsLim

`func (o *HostingSessionUserConfigData) GetMailingListsLim() int32`

GetMailingListsLim returns the MailingListsLim field if non-nil, zero value otherwise.

### GetMailingListsLimOk

`func (o *HostingSessionUserConfigData) GetMailingListsLimOk() (*int32, bool)`

GetMailingListsLimOk returns a tuple with the MailingListsLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailingListsLim

`func (o *HostingSessionUserConfigData) SetMailingListsLim(v int32)`

SetMailingListsLim sets MailingListsLim field to given value.

### HasMailingListsLim

`func (o *HostingSessionUserConfigData) HasMailingListsLim() bool`

HasMailingListsLim returns a boolean if a field has been set.

### GetMySqlDatabasesLim

`func (o *HostingSessionUserConfigData) GetMySqlDatabasesLim() int32`

GetMySqlDatabasesLim returns the MySqlDatabasesLim field if non-nil, zero value otherwise.

### GetMySqlDatabasesLimOk

`func (o *HostingSessionUserConfigData) GetMySqlDatabasesLimOk() (*int32, bool)`

GetMySqlDatabasesLimOk returns a tuple with the MySqlDatabasesLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMySqlDatabasesLim

`func (o *HostingSessionUserConfigData) SetMySqlDatabasesLim(v int32)`

SetMySqlDatabasesLim sets MySqlDatabasesLim field to given value.

### HasMySqlDatabasesLim

`func (o *HostingSessionUserConfigData) HasMySqlDatabasesLim() bool`

HasMySqlDatabasesLim returns a boolean if a field has been set.

### GetQuotaLim

`func (o *HostingSessionUserConfigData) GetQuotaLim() int32`

GetQuotaLim returns the QuotaLim field if non-nil, zero value otherwise.

### GetQuotaLimOk

`func (o *HostingSessionUserConfigData) GetQuotaLimOk() (*int32, bool)`

GetQuotaLimOk returns a tuple with the QuotaLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaLim

`func (o *HostingSessionUserConfigData) SetQuotaLim(v int32)`

SetQuotaLim sets QuotaLim field to given value.

### HasQuotaLim

`func (o *HostingSessionUserConfigData) HasQuotaLim() bool`

HasQuotaLim returns a boolean if a field has been set.

### GetSubdomainsLim

`func (o *HostingSessionUserConfigData) GetSubdomainsLim() int32`

GetSubdomainsLim returns the SubdomainsLim field if non-nil, zero value otherwise.

### GetSubdomainsLimOk

`func (o *HostingSessionUserConfigData) GetSubdomainsLimOk() (*int32, bool)`

GetSubdomainsLimOk returns a tuple with the SubdomainsLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubdomainsLim

`func (o *HostingSessionUserConfigData) SetSubdomainsLim(v int32)`

SetSubdomainsLim sets SubdomainsLim field to given value.

### HasSubdomainsLim

`func (o *HostingSessionUserConfigData) HasSubdomainsLim() bool`

HasSubdomainsLim returns a boolean if a field has been set.

### GetUsersLim

`func (o *HostingSessionUserConfigData) GetUsersLim() int32`

GetUsersLim returns the UsersLim field if non-nil, zero value otherwise.

### GetUsersLimOk

`func (o *HostingSessionUserConfigData) GetUsersLimOk() (*int32, bool)`

GetUsersLimOk returns a tuple with the UsersLim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsersLim

`func (o *HostingSessionUserConfigData) SetUsersLim(v int32)`

SetUsersLim sets UsersLim field to given value.

### HasUsersLim

`func (o *HostingSessionUserConfigData) HasUsersLim() bool`

HasUsersLim returns a boolean if a field has been set.

### GetUsersManageDomains

`func (o *HostingSessionUserConfigData) GetUsersManageDomains() int32`

GetUsersManageDomains returns the UsersManageDomains field if non-nil, zero value otherwise.

### GetUsersManageDomainsOk

`func (o *HostingSessionUserConfigData) GetUsersManageDomainsOk() (*int32, bool)`

GetUsersManageDomainsOk returns a tuple with the UsersManageDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsersManageDomains

`func (o *HostingSessionUserConfigData) SetUsersManageDomains(v int32)`

SetUsersManageDomains sets UsersManageDomains field to given value.

### HasUsersManageDomains

`func (o *HostingSessionUserConfigData) HasUsersManageDomains() bool`

HasUsersManageDomains returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


