# TestPayment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Chain** | Pointer to **string** |  | [optional] 
**ChainId** | Pointer to **NullableInt32** |  | [optional] 
**To** | Pointer to **string** | Your deposit address. | [optional] 
**Memo** | Pointer to **NullableString** |  | [optional] 
**Amount** | Pointer to **string** | The exact amount asked for. | [optional] 
**AmountBaseUnits** | Pointer to **string** |  | [optional] 
**From** | Pointer to **NullableString** | The customer&#39;s address. | [optional] 
**Txid** | Pointer to **NullableString** |  | [optional] 
**Deadline** | Pointer to **NullableTime** |  | [optional] 
**Found** | Pointer to [**NullableTestPaymentFound**](TestPaymentFound.md) |  | [optional] 

## Methods

### NewTestPayment

`func NewTestPayment() *TestPayment`

NewTestPayment instantiates a new TestPayment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestPaymentWithDefaults

`func NewTestPaymentWithDefaults() *TestPayment`

NewTestPaymentWithDefaults instantiates a new TestPayment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChain

`func (o *TestPayment) GetChain() string`

GetChain returns the Chain field if non-nil, zero value otherwise.

### GetChainOk

`func (o *TestPayment) GetChainOk() (*string, bool)`

GetChainOk returns a tuple with the Chain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChain

`func (o *TestPayment) SetChain(v string)`

SetChain sets Chain field to given value.

### HasChain

`func (o *TestPayment) HasChain() bool`

HasChain returns a boolean if a field has been set.

### GetChainId

`func (o *TestPayment) GetChainId() int32`

GetChainId returns the ChainId field if non-nil, zero value otherwise.

### GetChainIdOk

`func (o *TestPayment) GetChainIdOk() (*int32, bool)`

GetChainIdOk returns a tuple with the ChainId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChainId

`func (o *TestPayment) SetChainId(v int32)`

SetChainId sets ChainId field to given value.

### HasChainId

`func (o *TestPayment) HasChainId() bool`

HasChainId returns a boolean if a field has been set.

### SetChainIdNil

`func (o *TestPayment) SetChainIdNil(b bool)`

 SetChainIdNil sets the value for ChainId to be an explicit nil

### UnsetChainId
`func (o *TestPayment) UnsetChainId()`

UnsetChainId ensures that no value is present for ChainId, not even an explicit nil
### GetTo

`func (o *TestPayment) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *TestPayment) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *TestPayment) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *TestPayment) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetMemo

`func (o *TestPayment) GetMemo() string`

GetMemo returns the Memo field if non-nil, zero value otherwise.

### GetMemoOk

`func (o *TestPayment) GetMemoOk() (*string, bool)`

GetMemoOk returns a tuple with the Memo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemo

`func (o *TestPayment) SetMemo(v string)`

SetMemo sets Memo field to given value.

### HasMemo

`func (o *TestPayment) HasMemo() bool`

HasMemo returns a boolean if a field has been set.

### SetMemoNil

`func (o *TestPayment) SetMemoNil(b bool)`

 SetMemoNil sets the value for Memo to be an explicit nil

### UnsetMemo
`func (o *TestPayment) UnsetMemo()`

UnsetMemo ensures that no value is present for Memo, not even an explicit nil
### GetAmount

`func (o *TestPayment) GetAmount() string`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *TestPayment) GetAmountOk() (*string, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *TestPayment) SetAmount(v string)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *TestPayment) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetAmountBaseUnits

`func (o *TestPayment) GetAmountBaseUnits() string`

GetAmountBaseUnits returns the AmountBaseUnits field if non-nil, zero value otherwise.

### GetAmountBaseUnitsOk

`func (o *TestPayment) GetAmountBaseUnitsOk() (*string, bool)`

GetAmountBaseUnitsOk returns a tuple with the AmountBaseUnits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmountBaseUnits

`func (o *TestPayment) SetAmountBaseUnits(v string)`

SetAmountBaseUnits sets AmountBaseUnits field to given value.

### HasAmountBaseUnits

`func (o *TestPayment) HasAmountBaseUnits() bool`

HasAmountBaseUnits returns a boolean if a field has been set.

### GetFrom

`func (o *TestPayment) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *TestPayment) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *TestPayment) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *TestPayment) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### SetFromNil

`func (o *TestPayment) SetFromNil(b bool)`

 SetFromNil sets the value for From to be an explicit nil

### UnsetFrom
`func (o *TestPayment) UnsetFrom()`

UnsetFrom ensures that no value is present for From, not even an explicit nil
### GetTxid

`func (o *TestPayment) GetTxid() string`

GetTxid returns the Txid field if non-nil, zero value otherwise.

### GetTxidOk

`func (o *TestPayment) GetTxidOk() (*string, bool)`

GetTxidOk returns a tuple with the Txid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxid

`func (o *TestPayment) SetTxid(v string)`

SetTxid sets Txid field to given value.

### HasTxid

`func (o *TestPayment) HasTxid() bool`

HasTxid returns a boolean if a field has been set.

### SetTxidNil

`func (o *TestPayment) SetTxidNil(b bool)`

 SetTxidNil sets the value for Txid to be an explicit nil

### UnsetTxid
`func (o *TestPayment) UnsetTxid()`

UnsetTxid ensures that no value is present for Txid, not even an explicit nil
### GetDeadline

`func (o *TestPayment) GetDeadline() time.Time`

GetDeadline returns the Deadline field if non-nil, zero value otherwise.

### GetDeadlineOk

`func (o *TestPayment) GetDeadlineOk() (*time.Time, bool)`

GetDeadlineOk returns a tuple with the Deadline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeadline

`func (o *TestPayment) SetDeadline(v time.Time)`

SetDeadline sets Deadline field to given value.

### HasDeadline

`func (o *TestPayment) HasDeadline() bool`

HasDeadline returns a boolean if a field has been set.

### SetDeadlineNil

`func (o *TestPayment) SetDeadlineNil(b bool)`

 SetDeadlineNil sets the value for Deadline to be an explicit nil

### UnsetDeadline
`func (o *TestPayment) UnsetDeadline()`

UnsetDeadline ensures that no value is present for Deadline, not even an explicit nil
### GetFound

`func (o *TestPayment) GetFound() TestPaymentFound`

GetFound returns the Found field if non-nil, zero value otherwise.

### GetFoundOk

`func (o *TestPayment) GetFoundOk() (*TestPaymentFound, bool)`

GetFoundOk returns a tuple with the Found field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFound

`func (o *TestPayment) SetFound(v TestPaymentFound)`

SetFound sets Found field to given value.

### HasFound

`func (o *TestPayment) HasFound() bool`

HasFound returns a boolean if a field has been set.

### SetFoundNil

`func (o *TestPayment) SetFoundNil(b bool)`

 SetFoundNil sets the value for Found to be an explicit nil

### UnsetFound
`func (o *TestPayment) UnsetFound()`

UnsetFound ensures that no value is present for Found, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


