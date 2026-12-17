# CreateVerificationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomerRef** | **string** | Your reference for the customer: 1-64 characters from A-Z a-z 0-9 . _ : @ / -. Shown to the customer and signed in the statement; don&#39;t put personal data in it. | 
**Chain** | Pointer to **string** | Skip the chain picker and only accept proofs for this chain: a chain id (bitcoin, solana, cosmos-hub, lightning), a ticker (btc, sol), evm, an EVM network (base, arbitrum) or evm:&lt;chainId&gt;. A proof for another chain is refused; any EVM network satisfies an EVM chain. | [optional] 
**ExpectedAddress** | Pointer to **string** | If set, a proof for any other address fails. | [optional] 
**RedirectUrl** | Pointer to **string** | Where the signing page sends the customer afterwards. https only (http only for localhost). | [optional] 
**Metadata** | Pointer to **map[string]interface{}** | Your own data, returned as is. At most 4 KB of JSON. | [optional] 
**StatementNote** | Pointer to **string** | A short note added to the signed statement: up to 140 printable ASCII characters, without { }. | [optional] 
**ExpiresInMinutes** | Pointer to **int32** | How long the link stays open (default: the organization&#39;s setting). | [optional] 
**Language** | Pointer to **string** | The signing page&#39;s language (default: the customer&#39;s browser). | [optional] 

## Methods

### NewCreateVerificationRequest

`func NewCreateVerificationRequest(customerRef string, ) *CreateVerificationRequest`

NewCreateVerificationRequest instantiates a new CreateVerificationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateVerificationRequestWithDefaults

`func NewCreateVerificationRequestWithDefaults() *CreateVerificationRequest`

NewCreateVerificationRequestWithDefaults instantiates a new CreateVerificationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomerRef

`func (o *CreateVerificationRequest) GetCustomerRef() string`

GetCustomerRef returns the CustomerRef field if non-nil, zero value otherwise.

### GetCustomerRefOk

`func (o *CreateVerificationRequest) GetCustomerRefOk() (*string, bool)`

GetCustomerRefOk returns a tuple with the CustomerRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRef

`func (o *CreateVerificationRequest) SetCustomerRef(v string)`

SetCustomerRef sets CustomerRef field to given value.


### GetChain

`func (o *CreateVerificationRequest) GetChain() string`

GetChain returns the Chain field if non-nil, zero value otherwise.

### GetChainOk

`func (o *CreateVerificationRequest) GetChainOk() (*string, bool)`

GetChainOk returns a tuple with the Chain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChain

`func (o *CreateVerificationRequest) SetChain(v string)`

SetChain sets Chain field to given value.

### HasChain

`func (o *CreateVerificationRequest) HasChain() bool`

HasChain returns a boolean if a field has been set.

### GetExpectedAddress

`func (o *CreateVerificationRequest) GetExpectedAddress() string`

GetExpectedAddress returns the ExpectedAddress field if non-nil, zero value otherwise.

### GetExpectedAddressOk

`func (o *CreateVerificationRequest) GetExpectedAddressOk() (*string, bool)`

GetExpectedAddressOk returns a tuple with the ExpectedAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedAddress

`func (o *CreateVerificationRequest) SetExpectedAddress(v string)`

SetExpectedAddress sets ExpectedAddress field to given value.

### HasExpectedAddress

`func (o *CreateVerificationRequest) HasExpectedAddress() bool`

HasExpectedAddress returns a boolean if a field has been set.

### GetRedirectUrl

`func (o *CreateVerificationRequest) GetRedirectUrl() string`

GetRedirectUrl returns the RedirectUrl field if non-nil, zero value otherwise.

### GetRedirectUrlOk

`func (o *CreateVerificationRequest) GetRedirectUrlOk() (*string, bool)`

GetRedirectUrlOk returns a tuple with the RedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUrl

`func (o *CreateVerificationRequest) SetRedirectUrl(v string)`

SetRedirectUrl sets RedirectUrl field to given value.

### HasRedirectUrl

`func (o *CreateVerificationRequest) HasRedirectUrl() bool`

HasRedirectUrl returns a boolean if a field has been set.

### GetMetadata

`func (o *CreateVerificationRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *CreateVerificationRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *CreateVerificationRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *CreateVerificationRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetStatementNote

`func (o *CreateVerificationRequest) GetStatementNote() string`

GetStatementNote returns the StatementNote field if non-nil, zero value otherwise.

### GetStatementNoteOk

`func (o *CreateVerificationRequest) GetStatementNoteOk() (*string, bool)`

GetStatementNoteOk returns a tuple with the StatementNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatementNote

`func (o *CreateVerificationRequest) SetStatementNote(v string)`

SetStatementNote sets StatementNote field to given value.

### HasStatementNote

`func (o *CreateVerificationRequest) HasStatementNote() bool`

HasStatementNote returns a boolean if a field has been set.

### GetExpiresInMinutes

`func (o *CreateVerificationRequest) GetExpiresInMinutes() int32`

GetExpiresInMinutes returns the ExpiresInMinutes field if non-nil, zero value otherwise.

### GetExpiresInMinutesOk

`func (o *CreateVerificationRequest) GetExpiresInMinutesOk() (*int32, bool)`

GetExpiresInMinutesOk returns a tuple with the ExpiresInMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresInMinutes

`func (o *CreateVerificationRequest) SetExpiresInMinutes(v int32)`

SetExpiresInMinutes sets ExpiresInMinutes field to given value.

### HasExpiresInMinutes

`func (o *CreateVerificationRequest) HasExpiresInMinutes() bool`

HasExpiresInMinutes returns a boolean if a field has been set.

### GetLanguage

`func (o *CreateVerificationRequest) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *CreateVerificationRequest) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *CreateVerificationRequest) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *CreateVerificationRequest) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


