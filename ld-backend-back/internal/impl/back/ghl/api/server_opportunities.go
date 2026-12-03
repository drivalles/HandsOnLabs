package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/spec"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ghlApiServer) CreateOpportunity(ctx echo.Context, params opportunities.CreateOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetLostReason(ctx echo.Context, params opportunities.GetLostReasonParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetPipelines(ctx echo.Context, params opportunities.GetPipelinesParams) error {
	_, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	pipelines, err := s.listener.GetPipelines(params.LocationId)
	if err != nil {
		return handlerError(err)
	}
	result := opportunities.GetPipelinesSuccessfulResponseDto{
		Pipelines: &pipelines,
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) SearchOpportunity(ctx echo.Context, params opportunities.SearchOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) SearchOpportunitiesAdvanced(ctx echo.Context, params opportunities.SearchOpportunitiesAdvancedParams) error {
	_, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	var body opportunities.SearchOpportunitiesAdvancedJSONRequestBody
	err = ctx.Bind(&body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	filter := createSearchOpportunitiesParams(body)
	result, err := s.listener.SearchOpportunities(filter, int(body.Page), int(body.Limit))
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) UpsertOpportunity(ctx echo.Context, params opportunities.UpsertOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteOpportunity(ctx echo.Context, id string, params opportunities.DeleteOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetOpportunity(ctx echo.Context, id string, params opportunities.GetOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateOpportunity(ctx echo.Context, id string, params opportunities.UpdateOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) RemoveFollowersOpportunity(ctx echo.Context, id string, params opportunities.RemoveFollowersOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddFollowersOpportunity(ctx echo.Context, id string, params opportunities.AddFollowersOpportunityParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateOpportunityStatus(ctx echo.Context, id string, params opportunities.UpdateOpportunityStatusParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func createSearchOpportunitiesParams(body opportunities.SearchOpportunitiesAdvancedJSONRequestBody) ldspec.GHLSearchOpportunitiesFilter {
	filter := ldspec.GHLSearchOpportunitiesFilter{
		LocationId: body.LocationId,
	}
	if body.Filters == nil {
		return filter
	}
	for _, bf := range *body.Filters {
		if bf.Field == "pipeline_id" {
			filter.PipelineId = &bf.Value
		} else if bf.Field == "pipeline_stage_id" {
			filter.StageId = &bf.Value
		} else if bf.Field == "assigned_to" {
			filter.AssignedTo = &bf.Value
		} else if bf.Field == "contact_id" {
			filter.ContactId = &bf.Value
		} else if bf.Field == "id" {
			filter.OpportunityId = &bf.Value
		}
	}
	return filter
}
