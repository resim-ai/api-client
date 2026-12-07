package commands

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/resim-ai/api-client/api"
	. "github.com/resim-ai/api-client/ptr"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/mock"
)

func makeExperienceTags(start, n int) []api.ExperienceTag {
	tags := make([]api.ExperienceTag, n)
	for i := range tags {
		tags[i] = api.ExperienceTag{ExperienceTagID: uuid.New(), Name: fmt.Sprintf("tag-%d", start+i)}
	}
	return tags
}

func matchPageToken(token *string) any {
	return mock.MatchedBy(func(p any) bool {
		var got *string
		switch params := p.(type) {
		case *api.ListExperienceTagsParams:
			got = params.PageToken
		case *api.ListExperiencesWithExperienceTagParams:
			got = params.PageToken
		default:
			return false
		}
		if token == nil {
			return got == nil
		}
		return got != nil && *got == *token
	})
}

func okProject(projectID uuid.UUID) *api.GetProjectResponse {
	return &api.GetProjectResponse{HTTPResponse: &http.Response{StatusCode: http.StatusOK}, JSON200: &api.Project{ProjectID: projectID}}
}

func tagsPage(tags []api.ExperienceTag, next *string) *api.ListExperienceTagsResponse {
	return &api.ListExperienceTagsResponse{
		HTTPResponse: &http.Response{StatusCode: http.StatusOK},
		JSON200:      &api.ListExperienceTagsOutput{ExperienceTags: &tags, NextPageToken: next},
	}
}

func (s *CommandsSuite) TestListExperienceTagsEmptyFinalPage() {
	viper.Reset()
	defer viper.Reset()
	projectID := uuid.New()
	viper.Set(experienceTagProjectKey, projectID.String())
	s.mockClient.On("GetProjectWithResponse", matchContext, projectID).Return(okProject(projectID), nil)

	first, second := makeExperienceTags(0, 100), makeExperienceTags(100, 100)
	s.mockClient.On("ListExperienceTagsWithResponse", matchContext, projectID, matchPageToken(nil)).
		Return(tagsPage(first, Ptr("p2")), nil)
	s.mockClient.On("ListExperienceTagsWithResponse", matchContext, projectID, matchPageToken(Ptr("p2"))).
		Return(tagsPage(second, Ptr("p3")), nil)
	s.mockClient.On("ListExperienceTagsWithResponse", matchContext, projectID, matchPageToken(Ptr("p3"))).
		Return(tagsPage([]api.ExperienceTag{}, nil), nil)

	out := captureStdout(s, func() { listExperienceTags(nil, nil) })

	var got []api.ExperienceTag
	s.Require().NoError(json.Unmarshal([]byte(out), &got))
	s.Equal(append(first, second...), got)
}

func (s *CommandsSuite) TestListExperiencesWithTagEmptyFinalPage() {
	viper.Reset()
	defer viper.Reset()
	projectID, tagID := uuid.New(), uuid.New()
	viper.Set(experienceTagProjectKey, projectID.String())
	viper.Set(experienceTagNameKey, "my-tag")
	s.mockClient.On("GetProjectWithResponse", matchContext, projectID).Return(okProject(projectID), nil)
	s.mockClient.On("ListExperienceTagsWithResponse", matchContext, projectID, mock.Anything).
		Return(tagsPage([]api.ExperienceTag{{ExperienceTagID: tagID, Name: "my-tag"}}, nil), nil)

	experiences := make([]api.Experience, 100)
	for i := range experiences {
		experiences[i] = api.Experience{ExperienceID: uuid.New(), Name: fmt.Sprintf("exp-%d", i)}
	}
	empty := []api.Experience{}
	s.mockClient.On("ListExperiencesWithExperienceTagWithResponse", matchContext, projectID, tagID, matchPageToken(nil)).
		Return(&api.ListExperiencesWithExperienceTagResponse{
			HTTPResponse: &http.Response{StatusCode: http.StatusOK},
			JSON200:      &api.ListExperiencesOutput{Experiences: &experiences, NextPageToken: Ptr("p2")},
		}, nil)
	s.mockClient.On("ListExperiencesWithExperienceTagWithResponse", matchContext, projectID, tagID, matchPageToken(Ptr("p2"))).
		Return(&api.ListExperiencesWithExperienceTagResponse{
			HTTPResponse: &http.Response{StatusCode: http.StatusOK},
			JSON200:      &api.ListExperiencesOutput{Experiences: &empty},
		}, nil)

	out := captureStdout(s, func() { listExperiencesWithTag(nil, nil) })

	var got []api.Experience
	s.Require().NoError(json.Unmarshal([]byte(out), &got))
	s.Len(got, 100)
	s.Equal(experiences[0].ExperienceID, got[0].ExperienceID)
}

func (s *CommandsSuite) TestListExperienceTagsNone() {
	viper.Reset()
	defer viper.Reset()
	projectID := uuid.New()
	viper.Set(experienceTagProjectKey, projectID.String())
	s.mockClient.On("GetProjectWithResponse", matchContext, projectID).Return(okProject(projectID), nil)
	s.mockClient.On("ListExperienceTagsWithResponse", matchContext, projectID, matchPageToken(nil)).
		Return(tagsPage([]api.ExperienceTag{}, nil), nil)

	out := captureStdout(s, func() { listExperienceTags(nil, nil) })
	s.Equal("no experience tags\n", out)
}
