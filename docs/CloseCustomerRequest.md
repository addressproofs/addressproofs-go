# CloseCustomerRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomerRef** | **string** | Your reference for the customer: 1-64 characters from A-Z a-z 0-9 . _ : @ / -. Shown to the customer and signed in the statement; don&#39;t put personal data in it. | 
**ClosedOn** | Pointer to **string** | The day the relationship ended (YYYY-MM-DD); default today. Not in the future. | [optional] 

## Methods

### NewCloseCustomerRequest

`func NewCloseCustomerRequest(customerRef string, ) *CloseCustomerRequest`

NewCloseCustomerRequest instantiates a new CloseCustomerRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloseCustomerRequestWithDefaults

`func NewCloseCustomerRequestWithDefaults() *CloseCustomerRequest`

NewCloseCustomerRequestWithDefaults instantiates a new CloseCustomerRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomerRef

`func (o *CloseCustomerRequest) GetCustomerRef() string`

GetCustomerRef returns the CustomerRef field if non-nil, zero value otherwise.

### GetCustomerRefOk

`func (o *CloseCustomerRequest) GetCustomerRefOk() (*string, bool)`

GetCustomerRefOk returns a tuple with the CustomerRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRef

`func (o *CloseCustomerRequest) SetCustomerRef(v string)`

SetCustomerRef sets CustomerRef field to given value.


### GetClosedOn

`func (o *CloseCustomerRequest) GetClosedOn() string`

GetClosedOn returns the ClosedOn field if non-nil, zero value otherwise.

### GetClosedOnOk

`func (o *CloseCustomerRequest) GetClosedOnOk() (*string, bool)`

GetClosedOnOk returns a tuple with the ClosedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedOn

`func (o *CloseCustomerRequest) SetClosedOn(v string)`

SetClosedOn sets ClosedOn field to given value.

### HasClosedOn

`func (o *CloseCustomerRequest) HasClosedOn() bool`

HasClosedOn returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


