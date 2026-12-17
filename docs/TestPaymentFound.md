# TestPaymentFound

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Txid** | Pointer to **string** |  | [optional] 
**Confirmations** | Pointer to **int32** |  | [optional] 
**BlockTime** | Pointer to **NullableTime** |  | [optional] 

## Methods

### NewTestPaymentFound

`func NewTestPaymentFound() *TestPaymentFound`

NewTestPaymentFound instantiates a new TestPaymentFound object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestPaymentFoundWithDefaults

`func NewTestPaymentFoundWithDefaults() *TestPaymentFound`

NewTestPaymentFoundWithDefaults instantiates a new TestPaymentFound object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTxid

`func (o *TestPaymentFound) GetTxid() string`

GetTxid returns the Txid field if non-nil, zero value otherwise.

### GetTxidOk

`func (o *TestPaymentFound) GetTxidOk() (*string, bool)`

GetTxidOk returns a tuple with the Txid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxid

`func (o *TestPaymentFound) SetTxid(v string)`

SetTxid sets Txid field to given value.

### HasTxid

`func (o *TestPaymentFound) HasTxid() bool`

HasTxid returns a boolean if a field has been set.

### GetConfirmations

`func (o *TestPaymentFound) GetConfirmations() int32`

GetConfirmations returns the Confirmations field if non-nil, zero value otherwise.

### GetConfirmationsOk

`func (o *TestPaymentFound) GetConfirmationsOk() (*int32, bool)`

GetConfirmationsOk returns a tuple with the Confirmations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmations

`func (o *TestPaymentFound) SetConfirmations(v int32)`

SetConfirmations sets Confirmations field to given value.

### HasConfirmations

`func (o *TestPaymentFound) HasConfirmations() bool`

HasConfirmations returns a boolean if a field has been set.

### GetBlockTime

`func (o *TestPaymentFound) GetBlockTime() time.Time`

GetBlockTime returns the BlockTime field if non-nil, zero value otherwise.

### GetBlockTimeOk

`func (o *TestPaymentFound) GetBlockTimeOk() (*time.Time, bool)`

GetBlockTimeOk returns a tuple with the BlockTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockTime

`func (o *TestPaymentFound) SetBlockTime(v time.Time)`

SetBlockTime sets BlockTime field to given value.

### HasBlockTime

`func (o *TestPaymentFound) HasBlockTime() bool`

HasBlockTime returns a boolean if a field has been set.

### SetBlockTimeNil

`func (o *TestPaymentFound) SetBlockTimeNil(b bool)`

 SetBlockTimeNil sets the value for BlockTime to be an explicit nil

### UnsetBlockTime
`func (o *TestPaymentFound) UnsetBlockTime()`

UnsetBlockTime ensures that no value is present for BlockTime, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


