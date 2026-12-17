# AiReviewFindings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**WalletApp** | Pointer to **NullableString** |  | [optional] 
**AppKind** | Pointer to **string** |  | [optional] 
**AddressesVisible** | Pointer to **[]string** |  | [optional] 
**DeclaredAddressShown** | Pointer to **string** |  | [optional] 
**CodeShown** | Pointer to **bool** |  | [optional] 
**EditingSigns** | Pointer to **[]string** |  | [optional] 
**Assessment** | Pointer to **string** |  | [optional] 
**Summary** | Pointer to **string** |  | [optional] 

## Methods

### NewAiReviewFindings

`func NewAiReviewFindings() *AiReviewFindings`

NewAiReviewFindings instantiates a new AiReviewFindings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiReviewFindingsWithDefaults

`func NewAiReviewFindingsWithDefaults() *AiReviewFindings`

NewAiReviewFindingsWithDefaults instantiates a new AiReviewFindings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWalletApp

`func (o *AiReviewFindings) GetWalletApp() string`

GetWalletApp returns the WalletApp field if non-nil, zero value otherwise.

### GetWalletAppOk

`func (o *AiReviewFindings) GetWalletAppOk() (*string, bool)`

GetWalletAppOk returns a tuple with the WalletApp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWalletApp

`func (o *AiReviewFindings) SetWalletApp(v string)`

SetWalletApp sets WalletApp field to given value.

### HasWalletApp

`func (o *AiReviewFindings) HasWalletApp() bool`

HasWalletApp returns a boolean if a field has been set.

### SetWalletAppNil

`func (o *AiReviewFindings) SetWalletAppNil(b bool)`

 SetWalletAppNil sets the value for WalletApp to be an explicit nil

### UnsetWalletApp
`func (o *AiReviewFindings) UnsetWalletApp()`

UnsetWalletApp ensures that no value is present for WalletApp, not even an explicit nil
### GetAppKind

`func (o *AiReviewFindings) GetAppKind() string`

GetAppKind returns the AppKind field if non-nil, zero value otherwise.

### GetAppKindOk

`func (o *AiReviewFindings) GetAppKindOk() (*string, bool)`

GetAppKindOk returns a tuple with the AppKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppKind

`func (o *AiReviewFindings) SetAppKind(v string)`

SetAppKind sets AppKind field to given value.

### HasAppKind

`func (o *AiReviewFindings) HasAppKind() bool`

HasAppKind returns a boolean if a field has been set.

### GetAddressesVisible

`func (o *AiReviewFindings) GetAddressesVisible() []string`

GetAddressesVisible returns the AddressesVisible field if non-nil, zero value otherwise.

### GetAddressesVisibleOk

`func (o *AiReviewFindings) GetAddressesVisibleOk() (*[]string, bool)`

GetAddressesVisibleOk returns a tuple with the AddressesVisible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressesVisible

`func (o *AiReviewFindings) SetAddressesVisible(v []string)`

SetAddressesVisible sets AddressesVisible field to given value.

### HasAddressesVisible

`func (o *AiReviewFindings) HasAddressesVisible() bool`

HasAddressesVisible returns a boolean if a field has been set.

### GetDeclaredAddressShown

`func (o *AiReviewFindings) GetDeclaredAddressShown() string`

GetDeclaredAddressShown returns the DeclaredAddressShown field if non-nil, zero value otherwise.

### GetDeclaredAddressShownOk

`func (o *AiReviewFindings) GetDeclaredAddressShownOk() (*string, bool)`

GetDeclaredAddressShownOk returns a tuple with the DeclaredAddressShown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeclaredAddressShown

`func (o *AiReviewFindings) SetDeclaredAddressShown(v string)`

SetDeclaredAddressShown sets DeclaredAddressShown field to given value.

### HasDeclaredAddressShown

`func (o *AiReviewFindings) HasDeclaredAddressShown() bool`

HasDeclaredAddressShown returns a boolean if a field has been set.

### GetCodeShown

`func (o *AiReviewFindings) GetCodeShown() bool`

GetCodeShown returns the CodeShown field if non-nil, zero value otherwise.

### GetCodeShownOk

`func (o *AiReviewFindings) GetCodeShownOk() (*bool, bool)`

GetCodeShownOk returns a tuple with the CodeShown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodeShown

`func (o *AiReviewFindings) SetCodeShown(v bool)`

SetCodeShown sets CodeShown field to given value.

### HasCodeShown

`func (o *AiReviewFindings) HasCodeShown() bool`

HasCodeShown returns a boolean if a field has been set.

### GetEditingSigns

`func (o *AiReviewFindings) GetEditingSigns() []string`

GetEditingSigns returns the EditingSigns field if non-nil, zero value otherwise.

### GetEditingSignsOk

`func (o *AiReviewFindings) GetEditingSignsOk() (*[]string, bool)`

GetEditingSignsOk returns a tuple with the EditingSigns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditingSigns

`func (o *AiReviewFindings) SetEditingSigns(v []string)`

SetEditingSigns sets EditingSigns field to given value.

### HasEditingSigns

`func (o *AiReviewFindings) HasEditingSigns() bool`

HasEditingSigns returns a boolean if a field has been set.

### GetAssessment

`func (o *AiReviewFindings) GetAssessment() string`

GetAssessment returns the Assessment field if non-nil, zero value otherwise.

### GetAssessmentOk

`func (o *AiReviewFindings) GetAssessmentOk() (*string, bool)`

GetAssessmentOk returns a tuple with the Assessment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssessment

`func (o *AiReviewFindings) SetAssessment(v string)`

SetAssessment sets Assessment field to given value.

### HasAssessment

`func (o *AiReviewFindings) HasAssessment() bool`

HasAssessment returns a boolean if a field has been set.

### GetSummary

`func (o *AiReviewFindings) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *AiReviewFindings) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *AiReviewFindings) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *AiReviewFindings) HasSummary() bool`

HasSummary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


