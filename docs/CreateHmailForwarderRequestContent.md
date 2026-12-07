# CreateHmailForwarderRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Address** | **string** | Forwarder source address | 
**ForwardTo** | **[]string** | Destination address(es) to forward to | 

## Methods

### NewCreateHmailForwarderRequestContent

`func NewCreateHmailForwarderRequestContent(serviceId string, address string, forwardTo []string, ) *CreateHmailForwarderRequestContent`

NewCreateHmailForwarderRequestContent instantiates a new CreateHmailForwarderRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateHmailForwarderRequestContentWithDefaults

`func NewCreateHmailForwarderRequestContentWithDefaults() *CreateHmailForwarderRequestContent`

NewCreateHmailForwarderRequestContentWithDefaults instantiates a new CreateHmailForwarderRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *CreateHmailForwarderRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *CreateHmailForwarderRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *CreateHmailForwarderRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetAddress

`func (o *CreateHmailForwarderRequestContent) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *CreateHmailForwarderRequestContent) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *CreateHmailForwarderRequestContent) SetAddress(v string)`

SetAddress sets Address field to given value.


### GetForwardTo

`func (o *CreateHmailForwarderRequestContent) GetForwardTo() []string`

GetForwardTo returns the ForwardTo field if non-nil, zero value otherwise.

### GetForwardToOk

`func (o *CreateHmailForwarderRequestContent) GetForwardToOk() (*[]string, bool)`

GetForwardToOk returns a tuple with the ForwardTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTo

`func (o *CreateHmailForwarderRequestContent) SetForwardTo(v []string)`

SetForwardTo sets ForwardTo field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


