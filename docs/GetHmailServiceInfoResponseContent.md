# GetHmailServiceInfoResponseContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Data** | [**GetHmailServiceInfoData**](GetHmailServiceInfoData.md) |  | 

## Methods

### NewGetHmailServiceInfoResponseContent

`func NewGetHmailServiceInfoResponseContent(status OperationStatus, data GetHmailServiceInfoData, ) *GetHmailServiceInfoResponseContent`

NewGetHmailServiceInfoResponseContent instantiates a new GetHmailServiceInfoResponseContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetHmailServiceInfoResponseContentWithDefaults

`func NewGetHmailServiceInfoResponseContentWithDefaults() *GetHmailServiceInfoResponseContent`

NewGetHmailServiceInfoResponseContentWithDefaults instantiates a new GetHmailServiceInfoResponseContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetHmailServiceInfoResponseContent) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetHmailServiceInfoResponseContent) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetHmailServiceInfoResponseContent) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetData

`func (o *GetHmailServiceInfoResponseContent) GetData() GetHmailServiceInfoData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetHmailServiceInfoResponseContent) GetDataOk() (*GetHmailServiceInfoData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetHmailServiceInfoResponseContent) SetData(v GetHmailServiceInfoData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


