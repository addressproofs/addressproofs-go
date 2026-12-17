# CustomerClosure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomerRef** | **string** |  | 
**ClosedAt** | **time.Time** |  | 
**DeleteAfter** | Pointer to **NullableTime** | When the records become due for deletion under your retention rule; null if the rule doesn&#39;t count from closure. | [optional] 

## Methods

### NewCustomerClosure

`func NewCustomerClosure(customerRef string, closedAt time.Time, ) *CustomerClosure`

NewCustomerClosure instantiates a new CustomerClosure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomerClosureWithDefaults

`func NewCustomerClosureWithDefaults() *CustomerClosure`

NewCustomerClosureWithDefaults instantiates a new CustomerClosure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomerRef

`func (o *CustomerClosure) GetCustomerRef() string`

GetCustomerRef returns the CustomerRef field if non-nil, zero value otherwise.

### GetCustomerRefOk

`func (o *CustomerClosure) GetCustomerRefOk() (*string, bool)`

GetCustomerRefOk returns a tuple with the CustomerRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRef

`func (o *CustomerClosure) SetCustomerRef(v string)`

SetCustomerRef sets CustomerRef field to given value.


### GetClosedAt

`func (o *CustomerClosure) GetClosedAt() time.Time`

GetClosedAt returns the ClosedAt field if non-nil, zero value otherwise.

### GetClosedAtOk

`func (o *CustomerClosure) GetClosedAtOk() (*time.Time, bool)`

GetClosedAtOk returns a tuple with the ClosedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedAt

`func (o *CustomerClosure) SetClosedAt(v time.Time)`

SetClosedAt sets ClosedAt field to given value.


### GetDeleteAfter

`func (o *CustomerClosure) GetDeleteAfter() time.Time`

GetDeleteAfter returns the DeleteAfter field if non-nil, zero value otherwise.

### GetDeleteAfterOk

`func (o *CustomerClosure) GetDeleteAfterOk() (*time.Time, bool)`

GetDeleteAfterOk returns a tuple with the DeleteAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleteAfter

`func (o *CustomerClosure) SetDeleteAfter(v time.Time)`

SetDeleteAfter sets DeleteAfter field to given value.

### HasDeleteAfter

`func (o *CustomerClosure) HasDeleteAfter() bool`

HasDeleteAfter returns a boolean if a field has been set.

### SetDeleteAfterNil

`func (o *CustomerClosure) SetDeleteAfterNil(b bool)`

 SetDeleteAfterNil sets the value for DeleteAfter to be an explicit nil

### UnsetDeleteAfter
`func (o *CustomerClosure) UnsetDeleteAfter()`

UnsetDeleteAfter ensures that no value is present for DeleteAfter, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


