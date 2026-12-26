# Verification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Object** | **string** |  | 
**Status** | [**VerificationStatus**](VerificationStatus.md) |  | 
**CustomerRef** | **string** |  | 
**Chain** | Pointer to **NullableString** |  | [optional] 
**ExpectedAddress** | Pointer to **NullableString** |  | [optional] 
**Url** | Pointer to **NullableString** | The signing link to send to the customer, while pending. Single-use. Always null for read-only keys and in webhooks, since the link authorizes submitting a proof. It points to the shared signing page (verify.addressproofs.com) or to the organization&#39;s own signing domain. | [optional] 
**RedirectUrl** | Pointer to **NullableString** |  | [optional] 
**Metadata** | Pointer to **map[string]interface{}** |  | [optional] 
**CreatedAt** | **time.Time** |  | 
**ExpiresAt** | **time.Time** |  | 
**SubmittedAt** | Pointer to **NullableTime** |  | [optional] 
**CompletedAt** | Pointer to **NullableTime** |  | [optional] 
**Address** | Pointer to **NullableString** | The proven address, once submitted. | [optional] 
**WireChain** | Pointer to **NullableString** | The chain the proof is for, e.g. BTC-mainnet, ETH-mainnet. | [optional] 
**SignatureFormat** | Pointer to **NullableString** | How it was proven, e.g. eip191, bip137, bip322-simple, ton-proof, test-payment, screenshot, declaration. | [optional] 
**Method** | Pointer to **NullableString** | How the customer proved it, e.g. wallet, walletconnect, hardware, air-gapped, multisig, xpub, test-payment, screenshot, declaration. | [optional] 
**Wallet** | Pointer to **NullableString** | The wallet or device name, as reported. | [optional] 
**Proves** | Pointer to **NullableString** | What the proof shows: control means the customer can move funds, view_only means they can see payments to the address but not spend from it, and null means nothing is proven yet (or the verification failed, expired or was canceled). | [optional] 
**Statement** | Pointer to **NullableString** | The exact statement the customer signed. | [optional] 
**Checks** | Pointer to **[]string** | What the server verified. | [optional] 
**OnChainChecks** | Pointer to **[]string** | Checks that depend on the chain&#39;s state, for you to confirm where relevant. | [optional] 
**Xpub** | Pointer to [**NullableVerificationXpub**](VerificationXpub.md) |  | [optional] 
**FailureReason** | Pointer to **NullableString** |  | [optional] 
**StatementNote** | Pointer to **NullableString** |  | [optional] 
**Language** | Pointer to **NullableString** |  | [optional] 
**AiReview** | Pointer to [**NullableAiReview**](AiReview.md) |  | [optional] 
**TestPayment** | Pointer to [**NullableTestPayment**](TestPayment.md) |  | [optional] 
**Review** | Pointer to [**NullableReview**](Review.md) |  | [optional] 

## Methods

### NewVerification

`func NewVerification(id string, object string, status VerificationStatus, customerRef string, createdAt time.Time, expiresAt time.Time, ) *Verification`

NewVerification instantiates a new Verification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerificationWithDefaults

`func NewVerificationWithDefaults() *Verification`

NewVerificationWithDefaults instantiates a new Verification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Verification) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Verification) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Verification) SetId(v string)`

SetId sets Id field to given value.


### GetObject

`func (o *Verification) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *Verification) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *Verification) SetObject(v string)`

SetObject sets Object field to given value.


### GetStatus

`func (o *Verification) GetStatus() VerificationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Verification) GetStatusOk() (*VerificationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Verification) SetStatus(v VerificationStatus)`

SetStatus sets Status field to given value.


### GetCustomerRef

`func (o *Verification) GetCustomerRef() string`

GetCustomerRef returns the CustomerRef field if non-nil, zero value otherwise.

### GetCustomerRefOk

`func (o *Verification) GetCustomerRefOk() (*string, bool)`

GetCustomerRefOk returns a tuple with the CustomerRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRef

`func (o *Verification) SetCustomerRef(v string)`

SetCustomerRef sets CustomerRef field to given value.


### GetChain

`func (o *Verification) GetChain() string`

GetChain returns the Chain field if non-nil, zero value otherwise.

### GetChainOk

`func (o *Verification) GetChainOk() (*string, bool)`

GetChainOk returns a tuple with the Chain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChain

`func (o *Verification) SetChain(v string)`

SetChain sets Chain field to given value.

### HasChain

`func (o *Verification) HasChain() bool`

HasChain returns a boolean if a field has been set.

### SetChainNil

`func (o *Verification) SetChainNil(b bool)`

 SetChainNil sets the value for Chain to be an explicit nil

### UnsetChain
`func (o *Verification) UnsetChain()`

UnsetChain ensures that no value is present for Chain, not even an explicit nil
### GetExpectedAddress

`func (o *Verification) GetExpectedAddress() string`

GetExpectedAddress returns the ExpectedAddress field if non-nil, zero value otherwise.

### GetExpectedAddressOk

`func (o *Verification) GetExpectedAddressOk() (*string, bool)`

GetExpectedAddressOk returns a tuple with the ExpectedAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedAddress

`func (o *Verification) SetExpectedAddress(v string)`

SetExpectedAddress sets ExpectedAddress field to given value.

### HasExpectedAddress

`func (o *Verification) HasExpectedAddress() bool`

HasExpectedAddress returns a boolean if a field has been set.

### SetExpectedAddressNil

`func (o *Verification) SetExpectedAddressNil(b bool)`

 SetExpectedAddressNil sets the value for ExpectedAddress to be an explicit nil

### UnsetExpectedAddress
`func (o *Verification) UnsetExpectedAddress()`

UnsetExpectedAddress ensures that no value is present for ExpectedAddress, not even an explicit nil
### GetUrl

`func (o *Verification) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Verification) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Verification) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *Verification) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *Verification) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *Verification) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetRedirectUrl

`func (o *Verification) GetRedirectUrl() string`

GetRedirectUrl returns the RedirectUrl field if non-nil, zero value otherwise.

### GetRedirectUrlOk

`func (o *Verification) GetRedirectUrlOk() (*string, bool)`

GetRedirectUrlOk returns a tuple with the RedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUrl

`func (o *Verification) SetRedirectUrl(v string)`

SetRedirectUrl sets RedirectUrl field to given value.

### HasRedirectUrl

`func (o *Verification) HasRedirectUrl() bool`

HasRedirectUrl returns a boolean if a field has been set.

### SetRedirectUrlNil

`func (o *Verification) SetRedirectUrlNil(b bool)`

 SetRedirectUrlNil sets the value for RedirectUrl to be an explicit nil

### UnsetRedirectUrl
`func (o *Verification) UnsetRedirectUrl()`

UnsetRedirectUrl ensures that no value is present for RedirectUrl, not even an explicit nil
### GetMetadata

`func (o *Verification) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *Verification) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *Verification) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *Verification) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### SetMetadataNil

`func (o *Verification) SetMetadataNil(b bool)`

 SetMetadataNil sets the value for Metadata to be an explicit nil

### UnsetMetadata
`func (o *Verification) UnsetMetadata()`

UnsetMetadata ensures that no value is present for Metadata, not even an explicit nil
### GetCreatedAt

`func (o *Verification) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Verification) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Verification) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetExpiresAt

`func (o *Verification) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *Verification) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *Verification) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.


### GetSubmittedAt

`func (o *Verification) GetSubmittedAt() time.Time`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *Verification) GetSubmittedAtOk() (*time.Time, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *Verification) SetSubmittedAt(v time.Time)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *Verification) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### SetSubmittedAtNil

`func (o *Verification) SetSubmittedAtNil(b bool)`

 SetSubmittedAtNil sets the value for SubmittedAt to be an explicit nil

### UnsetSubmittedAt
`func (o *Verification) UnsetSubmittedAt()`

UnsetSubmittedAt ensures that no value is present for SubmittedAt, not even an explicit nil
### GetCompletedAt

`func (o *Verification) GetCompletedAt() time.Time`

GetCompletedAt returns the CompletedAt field if non-nil, zero value otherwise.

### GetCompletedAtOk

`func (o *Verification) GetCompletedAtOk() (*time.Time, bool)`

GetCompletedAtOk returns a tuple with the CompletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletedAt

`func (o *Verification) SetCompletedAt(v time.Time)`

SetCompletedAt sets CompletedAt field to given value.

### HasCompletedAt

`func (o *Verification) HasCompletedAt() bool`

HasCompletedAt returns a boolean if a field has been set.

### SetCompletedAtNil

`func (o *Verification) SetCompletedAtNil(b bool)`

 SetCompletedAtNil sets the value for CompletedAt to be an explicit nil

### UnsetCompletedAt
`func (o *Verification) UnsetCompletedAt()`

UnsetCompletedAt ensures that no value is present for CompletedAt, not even an explicit nil
### GetAddress

`func (o *Verification) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *Verification) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *Verification) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *Verification) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### SetAddressNil

`func (o *Verification) SetAddressNil(b bool)`

 SetAddressNil sets the value for Address to be an explicit nil

### UnsetAddress
`func (o *Verification) UnsetAddress()`

UnsetAddress ensures that no value is present for Address, not even an explicit nil
### GetWireChain

`func (o *Verification) GetWireChain() string`

GetWireChain returns the WireChain field if non-nil, zero value otherwise.

### GetWireChainOk

`func (o *Verification) GetWireChainOk() (*string, bool)`

GetWireChainOk returns a tuple with the WireChain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireChain

`func (o *Verification) SetWireChain(v string)`

SetWireChain sets WireChain field to given value.

### HasWireChain

`func (o *Verification) HasWireChain() bool`

HasWireChain returns a boolean if a field has been set.

### SetWireChainNil

`func (o *Verification) SetWireChainNil(b bool)`

 SetWireChainNil sets the value for WireChain to be an explicit nil

### UnsetWireChain
`func (o *Verification) UnsetWireChain()`

UnsetWireChain ensures that no value is present for WireChain, not even an explicit nil
### GetSignatureFormat

`func (o *Verification) GetSignatureFormat() string`

GetSignatureFormat returns the SignatureFormat field if non-nil, zero value otherwise.

### GetSignatureFormatOk

`func (o *Verification) GetSignatureFormatOk() (*string, bool)`

GetSignatureFormatOk returns a tuple with the SignatureFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureFormat

`func (o *Verification) SetSignatureFormat(v string)`

SetSignatureFormat sets SignatureFormat field to given value.

### HasSignatureFormat

`func (o *Verification) HasSignatureFormat() bool`

HasSignatureFormat returns a boolean if a field has been set.

### SetSignatureFormatNil

`func (o *Verification) SetSignatureFormatNil(b bool)`

 SetSignatureFormatNil sets the value for SignatureFormat to be an explicit nil

### UnsetSignatureFormat
`func (o *Verification) UnsetSignatureFormat()`

UnsetSignatureFormat ensures that no value is present for SignatureFormat, not even an explicit nil
### GetMethod

`func (o *Verification) GetMethod() string`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *Verification) GetMethodOk() (*string, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *Verification) SetMethod(v string)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *Verification) HasMethod() bool`

HasMethod returns a boolean if a field has been set.

### SetMethodNil

`func (o *Verification) SetMethodNil(b bool)`

 SetMethodNil sets the value for Method to be an explicit nil

### UnsetMethod
`func (o *Verification) UnsetMethod()`

UnsetMethod ensures that no value is present for Method, not even an explicit nil
### GetWallet

`func (o *Verification) GetWallet() string`

GetWallet returns the Wallet field if non-nil, zero value otherwise.

### GetWalletOk

`func (o *Verification) GetWalletOk() (*string, bool)`

GetWalletOk returns a tuple with the Wallet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWallet

`func (o *Verification) SetWallet(v string)`

SetWallet sets Wallet field to given value.

### HasWallet

`func (o *Verification) HasWallet() bool`

HasWallet returns a boolean if a field has been set.

### SetWalletNil

`func (o *Verification) SetWalletNil(b bool)`

 SetWalletNil sets the value for Wallet to be an explicit nil

### UnsetWallet
`func (o *Verification) UnsetWallet()`

UnsetWallet ensures that no value is present for Wallet, not even an explicit nil
### GetProves

`func (o *Verification) GetProves() string`

GetProves returns the Proves field if non-nil, zero value otherwise.

### GetProvesOk

`func (o *Verification) GetProvesOk() (*string, bool)`

GetProvesOk returns a tuple with the Proves field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProves

`func (o *Verification) SetProves(v string)`

SetProves sets Proves field to given value.

### HasProves

`func (o *Verification) HasProves() bool`

HasProves returns a boolean if a field has been set.

### SetProvesNil

`func (o *Verification) SetProvesNil(b bool)`

 SetProvesNil sets the value for Proves to be an explicit nil

### UnsetProves
`func (o *Verification) UnsetProves()`

UnsetProves ensures that no value is present for Proves, not even an explicit nil
### GetStatement

`func (o *Verification) GetStatement() string`

GetStatement returns the Statement field if non-nil, zero value otherwise.

### GetStatementOk

`func (o *Verification) GetStatementOk() (*string, bool)`

GetStatementOk returns a tuple with the Statement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatement

`func (o *Verification) SetStatement(v string)`

SetStatement sets Statement field to given value.

### HasStatement

`func (o *Verification) HasStatement() bool`

HasStatement returns a boolean if a field has been set.

### SetStatementNil

`func (o *Verification) SetStatementNil(b bool)`

 SetStatementNil sets the value for Statement to be an explicit nil

### UnsetStatement
`func (o *Verification) UnsetStatement()`

UnsetStatement ensures that no value is present for Statement, not even an explicit nil
### GetChecks

`func (o *Verification) GetChecks() []string`

GetChecks returns the Checks field if non-nil, zero value otherwise.

### GetChecksOk

`func (o *Verification) GetChecksOk() (*[]string, bool)`

GetChecksOk returns a tuple with the Checks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChecks

`func (o *Verification) SetChecks(v []string)`

SetChecks sets Checks field to given value.

### HasChecks

`func (o *Verification) HasChecks() bool`

HasChecks returns a boolean if a field has been set.

### GetOnChainChecks

`func (o *Verification) GetOnChainChecks() []string`

GetOnChainChecks returns the OnChainChecks field if non-nil, zero value otherwise.

### GetOnChainChecksOk

`func (o *Verification) GetOnChainChecksOk() (*[]string, bool)`

GetOnChainChecksOk returns a tuple with the OnChainChecks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnChainChecks

`func (o *Verification) SetOnChainChecks(v []string)`

SetOnChainChecks sets OnChainChecks field to given value.

### HasOnChainChecks

`func (o *Verification) HasOnChainChecks() bool`

HasOnChainChecks returns a boolean if a field has been set.

### GetXpub

`func (o *Verification) GetXpub() VerificationXpub`

GetXpub returns the Xpub field if non-nil, zero value otherwise.

### GetXpubOk

`func (o *Verification) GetXpubOk() (*VerificationXpub, bool)`

GetXpubOk returns a tuple with the Xpub field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetXpub

`func (o *Verification) SetXpub(v VerificationXpub)`

SetXpub sets Xpub field to given value.

### HasXpub

`func (o *Verification) HasXpub() bool`

HasXpub returns a boolean if a field has been set.

### SetXpubNil

`func (o *Verification) SetXpubNil(b bool)`

 SetXpubNil sets the value for Xpub to be an explicit nil

### UnsetXpub
`func (o *Verification) UnsetXpub()`

UnsetXpub ensures that no value is present for Xpub, not even an explicit nil
### GetFailureReason

`func (o *Verification) GetFailureReason() string`

GetFailureReason returns the FailureReason field if non-nil, zero value otherwise.

### GetFailureReasonOk

`func (o *Verification) GetFailureReasonOk() (*string, bool)`

GetFailureReasonOk returns a tuple with the FailureReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureReason

`func (o *Verification) SetFailureReason(v string)`

SetFailureReason sets FailureReason field to given value.

### HasFailureReason

`func (o *Verification) HasFailureReason() bool`

HasFailureReason returns a boolean if a field has been set.

### SetFailureReasonNil

`func (o *Verification) SetFailureReasonNil(b bool)`

 SetFailureReasonNil sets the value for FailureReason to be an explicit nil

### UnsetFailureReason
`func (o *Verification) UnsetFailureReason()`

UnsetFailureReason ensures that no value is present for FailureReason, not even an explicit nil
### GetStatementNote

`func (o *Verification) GetStatementNote() string`

GetStatementNote returns the StatementNote field if non-nil, zero value otherwise.

### GetStatementNoteOk

`func (o *Verification) GetStatementNoteOk() (*string, bool)`

GetStatementNoteOk returns a tuple with the StatementNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatementNote

`func (o *Verification) SetStatementNote(v string)`

SetStatementNote sets StatementNote field to given value.

### HasStatementNote

`func (o *Verification) HasStatementNote() bool`

HasStatementNote returns a boolean if a field has been set.

### SetStatementNoteNil

`func (o *Verification) SetStatementNoteNil(b bool)`

 SetStatementNoteNil sets the value for StatementNote to be an explicit nil

### UnsetStatementNote
`func (o *Verification) UnsetStatementNote()`

UnsetStatementNote ensures that no value is present for StatementNote, not even an explicit nil
### GetLanguage

`func (o *Verification) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *Verification) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *Verification) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *Verification) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### SetLanguageNil

`func (o *Verification) SetLanguageNil(b bool)`

 SetLanguageNil sets the value for Language to be an explicit nil

### UnsetLanguage
`func (o *Verification) UnsetLanguage()`

UnsetLanguage ensures that no value is present for Language, not even an explicit nil
### GetAiReview

`func (o *Verification) GetAiReview() AiReview`

GetAiReview returns the AiReview field if non-nil, zero value otherwise.

### GetAiReviewOk

`func (o *Verification) GetAiReviewOk() (*AiReview, bool)`

GetAiReviewOk returns a tuple with the AiReview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiReview

`func (o *Verification) SetAiReview(v AiReview)`

SetAiReview sets AiReview field to given value.

### HasAiReview

`func (o *Verification) HasAiReview() bool`

HasAiReview returns a boolean if a field has been set.

### SetAiReviewNil

`func (o *Verification) SetAiReviewNil(b bool)`

 SetAiReviewNil sets the value for AiReview to be an explicit nil

### UnsetAiReview
`func (o *Verification) UnsetAiReview()`

UnsetAiReview ensures that no value is present for AiReview, not even an explicit nil
### GetTestPayment

`func (o *Verification) GetTestPayment() TestPayment`

GetTestPayment returns the TestPayment field if non-nil, zero value otherwise.

### GetTestPaymentOk

`func (o *Verification) GetTestPaymentOk() (*TestPayment, bool)`

GetTestPaymentOk returns a tuple with the TestPayment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestPayment

`func (o *Verification) SetTestPayment(v TestPayment)`

SetTestPayment sets TestPayment field to given value.

### HasTestPayment

`func (o *Verification) HasTestPayment() bool`

HasTestPayment returns a boolean if a field has been set.

### SetTestPaymentNil

`func (o *Verification) SetTestPaymentNil(b bool)`

 SetTestPaymentNil sets the value for TestPayment to be an explicit nil

### UnsetTestPayment
`func (o *Verification) UnsetTestPayment()`

UnsetTestPayment ensures that no value is present for TestPayment, not even an explicit nil
### GetReview

`func (o *Verification) GetReview() Review`

GetReview returns the Review field if non-nil, zero value otherwise.

### GetReviewOk

`func (o *Verification) GetReviewOk() (*Review, bool)`

GetReviewOk returns a tuple with the Review field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReview

`func (o *Verification) SetReview(v Review)`

SetReview sets Review field to given value.

### HasReview

`func (o *Verification) HasReview() bool`

HasReview returns a boolean if a field has been set.

### SetReviewNil

`func (o *Verification) SetReviewNil(b bool)`

 SetReviewNil sets the value for Review to be an explicit nil

### UnsetReview
`func (o *Verification) UnsetReview()`

UnsetReview ensures that no value is present for Review, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


