package commands

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/resim-ai/api-client/api"
	"github.com/stretchr/testify/mock"
)

func (s *CommandsSuite) TestGetBranchIDTakesMostRecentlyActiveOfSameName() {
	projectID := uuid.New()
	activeID := uuid.New()

	s.mockClient.On("ListBranchesForProjectWithResponse", matchContext, projectID, mock.MatchedBy(func(p *api.ListBranchesForProjectParams) bool {
		return p.Name != nil && *p.Name == "feature-x" &&
			p.OrderBy != nil && *p.OrderBy == api.ListBranchesForProjectParamsOrderByActivity
	})).Return(&api.ListBranchesForProjectResponse{
		HTTPResponse: &http.Response{StatusCode: http.StatusOK},
		JSON200: &api.ListBranchesOutput{
			Branches: &[]api.Branch{
				{BranchID: uuid.New(), Name: "feature-x-2"},
				{BranchID: activeID, Name: "feature-x"},
				{BranchID: uuid.New(), Name: "feature-x"},
			},
		},
	}, nil).Once()

	s.Equal(activeID, getBranchID(s.mockClient, projectID, "feature-x", true))
}
