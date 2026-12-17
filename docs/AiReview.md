# AiReview

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Model** | Pointer to **string** |  | [optional] 
**At** | Pointer to **time.Time** |  | [optional] 
**Findings** | Pointer to [**NullableAiReviewFindings**](AiReviewFindings.md) |  | [optional] 
**AddressMatch** | Pointer to **NullableBool** |  | [optional] 
**App** | Pointer to [**NullableAiReviewApp**](AiReviewApp.md) |  | [optional] 
**Error** | Pointer to **NullableString** |  | [optional] 
**InferenceGeo** | Pointer to **NullableString** | Where the Claude API ran the check, as it reported it (requested: us). | [optional] 

## Methods

### NewAiReview

`func NewAiReview() *AiReview`

NewAiReview instantiates a new AiReview object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiReviewWithDefaults

`func NewAiReviewWithDefaults() *AiReview`

NewAiReviewWithDefaults instantiates a new AiReview object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModel

`func (o *AiReview) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *AiReview) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *AiReview) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *AiReview) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetAt

`func (o *AiReview) GetAt() time.Time`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *AiReview) GetAtOk() (*time.Time, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *AiReview) SetAt(v time.Time)`

SetAt sets At field to given value.

### HasAt

`func (o *AiReview) HasAt() bool`

HasAt returns a boolean if a field has been set.

### GetFindings

`func (o *AiReview) GetFindings() AiReviewFindings`

GetFindings returns the Findings field if non-nil, zero value otherwise.

### GetFindingsOk

`func (o *AiReview) GetFindingsOk() (*AiReviewFindings, bool)`

GetFindingsOk returns a tuple with the Findings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFindings

`func (o *AiReview) SetFindings(v AiReviewFindings)`

SetFindings sets Findings field to given value.

### HasFindings

`func (o *AiReview) HasFindings() bool`

HasFindings returns a boolean if a field has been set.

### SetFindingsNil

`func (o *AiReview) SetFindingsNil(b bool)`

 SetFindingsNil sets the value for Findings to be an explicit nil

### UnsetFindings
`func (o *AiReview) UnsetFindings()`

UnsetFindings ensures that no value is present for Findings, not even an explicit nil
### GetAddressMatch

`func (o *AiReview) GetAddressMatch() bool`

GetAddressMatch returns the AddressMatch field if non-nil, zero value otherwise.

### GetAddressMatchOk

`func (o *AiReview) GetAddressMatchOk() (*bool, bool)`

GetAddressMatchOk returns a tuple with the AddressMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressMatch

`func (o *AiReview) SetAddressMatch(v bool)`

SetAddressMatch sets AddressMatch field to given value.

### HasAddressMatch

`func (o *AiReview) HasAddressMatch() bool`

HasAddressMatch returns a boolean if a field has been set.

### SetAddressMatchNil

`func (o *AiReview) SetAddressMatchNil(b bool)`

 SetAddressMatchNil sets the value for AddressMatch to be an explicit nil

### UnsetAddressMatch
`func (o *AiReview) UnsetAddressMatch()`

UnsetAddressMatch ensures that no value is present for AddressMatch, not even an explicit nil
### GetApp

`func (o *AiReview) GetApp() AiReviewApp`

GetApp returns the App field if non-nil, zero value otherwise.

### GetAppOk

`func (o *AiReview) GetAppOk() (*AiReviewApp, bool)`

GetAppOk returns a tuple with the App field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApp

`func (o *AiReview) SetApp(v AiReviewApp)`

SetApp sets App field to given value.

### HasApp

`func (o *AiReview) HasApp() bool`

HasApp returns a boolean if a field has been set.

### SetAppNil

`func (o *AiReview) SetAppNil(b bool)`

 SetAppNil sets the value for App to be an explicit nil

### UnsetApp
`func (o *AiReview) UnsetApp()`

UnsetApp ensures that no value is present for App, not even an explicit nil
### GetError

`func (o *AiReview) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *AiReview) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *AiReview) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *AiReview) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *AiReview) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *AiReview) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetInferenceGeo

`func (o *AiReview) GetInferenceGeo() string`

GetInferenceGeo returns the InferenceGeo field if non-nil, zero value otherwise.

### GetInferenceGeoOk

`func (o *AiReview) GetInferenceGeoOk() (*string, bool)`

GetInferenceGeoOk returns a tuple with the InferenceGeo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInferenceGeo

`func (o *AiReview) SetInferenceGeo(v string)`

SetInferenceGeo sets InferenceGeo field to given value.

### HasInferenceGeo

`func (o *AiReview) HasInferenceGeo() bool`

HasInferenceGeo returns a boolean if a field has been set.

### SetInferenceGeoNil

`func (o *AiReview) SetInferenceGeoNil(b bool)`

 SetInferenceGeoNil sets the value for InferenceGeo to be an explicit nil

### UnsetInferenceGeo
`func (o *AiReview) UnsetInferenceGeo()`

UnsetInferenceGeo ensures that no value is present for InferenceGeo, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


