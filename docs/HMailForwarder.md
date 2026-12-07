# HMailForwarder

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to **string** | Forwarder source address | [optional] 
**ForwardTo** | Pointer to **[]string** | Destination addresses | [optional] 

## Methods

### NewHMailForwarder

`func NewHMailForwarder() *HMailForwarder`

NewHMailForwarder instantiates a new HMailForwarder object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHMailForwarderWithDefaults

`func NewHMailForwarderWithDefaults() *HMailForwarder`

NewHMailForwarderWithDefaults instantiates a new HMailForwarder object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *HMailForwarder) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *HMailForwarder) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *HMailForwarder) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *HMailForwarder) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetForwardTo

`func (o *HMailForwarder) GetForwardTo() []string`

GetForwardTo returns the ForwardTo field if non-nil, zero value otherwise.

### GetForwardToOk

`func (o *HMailForwarder) GetForwardToOk() (*[]string, bool)`

GetForwardToOk returns a tuple with the ForwardTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTo

`func (o *HMailForwarder) SetForwardTo(v []string)`

SetForwardTo sets ForwardTo field to given value.

### HasForwardTo

`func (o *HMailForwarder) HasForwardTo() bool`

HasForwardTo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


