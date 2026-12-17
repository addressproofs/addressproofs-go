# CustomerReopened

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomerRef** | **string** |  | 
**Reopened** | **bool** | False if the customer wasn&#39;t closed. | 

## Methods

### NewCustomerReopened

`func NewCustomerReopened(customerRef string, reopened bool, ) *CustomerReopened`

NewCustomerReopened instantiates a new CustomerReopened object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomerReopenedWithDefaults

`func NewCustomerReopenedWithDefaults() *CustomerReopened`

NewCustomerReopenedWithDefaults instantiates a new CustomerReopened object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomerRef

`func (o *CustomerReopened) GetCustomerRef() string`

GetCustomerRef returns the CustomerRef field if non-nil, zero value otherwise.

### GetCustomerRefOk

`func (o *CustomerReopened) GetCustomerRefOk() (*string, bool)`

GetCustomerRefOk returns a tuple with the CustomerRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRef

`func (o *CustomerReopened) SetCustomerRef(v string)`

SetCustomerRef sets CustomerRef field to given value.


### GetReopened

`func (o *CustomerReopened) GetReopened() bool`

GetReopened returns the Reopened field if non-nil, zero value otherwise.

### GetReopenedOk

`func (o *CustomerReopened) GetReopenedOk() (*bool, bool)`

GetReopenedOk returns a tuple with the Reopened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReopened

`func (o *CustomerReopened) SetReopened(v bool)`

SetReopened sets Reopened field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


