# ReviewRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Decision** | **string** |  | 
**Note** | Pointer to **string** | Required to reject; shown on the verification. Longer notes are cut at 500 characters. | [optional] 

## Methods

### NewReviewRequest

`func NewReviewRequest(decision string, ) *ReviewRequest`

NewReviewRequest instantiates a new ReviewRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReviewRequestWithDefaults

`func NewReviewRequestWithDefaults() *ReviewRequest`

NewReviewRequestWithDefaults instantiates a new ReviewRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDecision

`func (o *ReviewRequest) GetDecision() string`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *ReviewRequest) GetDecisionOk() (*string, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *ReviewRequest) SetDecision(v string)`

SetDecision sets Decision field to given value.


### GetNote

`func (o *ReviewRequest) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *ReviewRequest) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *ReviewRequest) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *ReviewRequest) HasNote() bool`

HasNote returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


