# CustomerErased

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomerRef** | **string** |  | 
**DeletedVerifications** | **int32** |  | 
**PurgedAfterDays** | **int32** |  | 

## Methods

### NewCustomerErased

`func NewCustomerErased(customerRef string, deletedVerifications int32, purgedAfterDays int32, ) *CustomerErased`

NewCustomerErased instantiates a new CustomerErased object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomerErasedWithDefaults

`func NewCustomerErasedWithDefaults() *CustomerErased`

NewCustomerErasedWithDefaults instantiates a new CustomerErased object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomerRef

`func (o *CustomerErased) GetCustomerRef() string`

GetCustomerRef returns the CustomerRef field if non-nil, zero value otherwise.

### GetCustomerRefOk

`func (o *CustomerErased) GetCustomerRefOk() (*string, bool)`

GetCustomerRefOk returns a tuple with the CustomerRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRef

`func (o *CustomerErased) SetCustomerRef(v string)`

SetCustomerRef sets CustomerRef field to given value.


### GetDeletedVerifications

`func (o *CustomerErased) GetDeletedVerifications() int32`

GetDeletedVerifications returns the DeletedVerifications field if non-nil, zero value otherwise.

### GetDeletedVerificationsOk

`func (o *CustomerErased) GetDeletedVerificationsOk() (*int32, bool)`

GetDeletedVerificationsOk returns a tuple with the DeletedVerifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletedVerifications

`func (o *CustomerErased) SetDeletedVerifications(v int32)`

SetDeletedVerifications sets DeletedVerifications field to given value.


### GetPurgedAfterDays

`func (o *CustomerErased) GetPurgedAfterDays() int32`

GetPurgedAfterDays returns the PurgedAfterDays field if non-nil, zero value otherwise.

### GetPurgedAfterDaysOk

`func (o *CustomerErased) GetPurgedAfterDaysOk() (*int32, bool)`

GetPurgedAfterDaysOk returns a tuple with the PurgedAfterDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurgedAfterDays

`func (o *CustomerErased) SetPurgedAfterDays(v int32)`

SetPurgedAfterDays sets PurgedAfterDays field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


