# Review

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Decision** | Pointer to **string** |  | [optional] 
**By** | Pointer to **string** |  | [optional] 
**At** | Pointer to **time.Time** |  | [optional] 
**Note** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewReview

`func NewReview() *Review`

NewReview instantiates a new Review object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReviewWithDefaults

`func NewReviewWithDefaults() *Review`

NewReviewWithDefaults instantiates a new Review object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDecision

`func (o *Review) GetDecision() string`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *Review) GetDecisionOk() (*string, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *Review) SetDecision(v string)`

SetDecision sets Decision field to given value.

### HasDecision

`func (o *Review) HasDecision() bool`

HasDecision returns a boolean if a field has been set.

### GetBy

`func (o *Review) GetBy() string`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *Review) GetByOk() (*string, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *Review) SetBy(v string)`

SetBy sets By field to given value.

### HasBy

`func (o *Review) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetAt

`func (o *Review) GetAt() time.Time`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *Review) GetAtOk() (*time.Time, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *Review) SetAt(v time.Time)`

SetAt sets At field to given value.

### HasAt

`func (o *Review) HasAt() bool`

HasAt returns a boolean if a field has been set.

### GetNote

`func (o *Review) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *Review) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *Review) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *Review) HasNote() bool`

HasNote returns a boolean if a field has been set.

### SetNoteNil

`func (o *Review) SetNoteNil(b bool)`

 SetNoteNil sets the value for Note to be an explicit nil

### UnsetNote
`func (o *Review) UnsetNote()`

UnsetNote ensures that no value is present for Note, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


