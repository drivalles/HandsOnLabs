package ldtenant_test

import (
	ldconn "ld-backend/internal/impl/back/db/conn"
	ldtenant "ld-backend/internal/impl/back/db/tenant"
	ldutils "ld-backend/internal/impl/core/utils"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testNewLeadsStage(t *testing.T, d ldconn.TestDriver) {
	t.Run("not set", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		stage, err := repo.GetNewLeadsStage()
		require.NoError(t, err)
		assert.Nil(t, stage)
	})

	t.Run("sets the stage, returned with its pipeline", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		pipeline := savePipeline(t, repo, "pipeline-1")
		stage := saveStage(t, repo, pipeline, "stage-1")

		require.NoError(t, repo.SetNewLeadsStage(stage.ID))

		found, err := repo.GetNewLeadsStage()
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.Equal(t, stage.ID, found.ID)
		require.NotNil(t, found.Pipeline)
		assert.Equal(t, "pipeline-1", found.Pipeline.GHLId)
	})

	t.Run("changes the stage", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		pipeline := savePipeline(t, repo, "pipeline-1")
		first := saveStage(t, repo, pipeline, "stage-1")
		second := saveStage(t, repo, pipeline, "stage-2")
		require.NoError(t, repo.SetNewLeadsStage(first.ID))

		require.NoError(t, repo.SetNewLeadsStage(second.ID))

		found, err := repo.GetNewLeadsStage()
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.Equal(t, second.ID, found.ID)
	})

	t.Run("keeps the disposition field", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		pipeline := savePipeline(t, repo, "pipeline-1")
		stage := saveStage(t, repo, pipeline, "stage-1")
		require.NoError(t, repo.SetDispositionField("field-1"))

		require.NoError(t, repo.SetNewLeadsStage(stage.ID))

		field, err := repo.GetDispositionField()
		require.NoError(t, err)
		assert.Equal(t, "field-1", field)
	})
}

func testDispositionField(t *testing.T, d ldconn.TestDriver) {
	t.Run("not set", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		field, err := repo.GetDispositionField()
		require.NoError(t, err)
		assert.Empty(t, field)
	})

	t.Run("sets and changes the field", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		require.NoError(t, repo.SetDispositionField("field-1"))
		field, err := repo.GetDispositionField()
		require.NoError(t, err)
		assert.Equal(t, "field-1", field)

		require.NoError(t, repo.SetDispositionField("field-2"))
		field, err = repo.GetDispositionField()
		require.NoError(t, err)
		assert.Equal(t, "field-2", field)
	})

	t.Run("keeps the new leads stage", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		pipeline := savePipeline(t, repo, "pipeline-1")
		stage := saveStage(t, repo, pipeline, "stage-1")
		require.NoError(t, repo.SetNewLeadsStage(stage.ID))

		require.NoError(t, repo.SetDispositionField("field-1"))

		found, err := repo.GetNewLeadsStage()
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.Equal(t, stage.ID, found.ID)
	})
}

func testDidSettings(t *testing.T, d ldconn.TestDriver) {
	t.Run("not set", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		dailyCap, dialMode, err := repo.GetDidSettings()
		require.NoError(t, err)
		assert.Nil(t, dailyCap)
		assert.Nil(t, dialMode)
	})

	t.Run("sets and changes the settings", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		require.NoError(t, repo.SetDidSettings(ldutils.Ptr(uint(100)), ldutils.Ptr("power")))

		dailyCap, dialMode, err := repo.GetDidSettings()
		require.NoError(t, err)
		assert.Equal(t, ldutils.Ptr(uint(100)), dailyCap)
		assert.Equal(t, ldutils.Ptr("power"), dialMode)

		require.NoError(t, repo.SetDidSettings(ldutils.Ptr(uint(0)), ldutils.Ptr("preview")))

		dailyCap, dialMode, err = repo.GetDidSettings()
		require.NoError(t, err)
		assert.Equal(t, ldutils.Ptr(uint(0)), dailyCap, "a cap of zero is kept, not cleared")
		assert.Equal(t, ldutils.Ptr("preview"), dialMode)
	})

	t.Run("nil clears a setting", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		require.NoError(t, repo.SetDidSettings(ldutils.Ptr(uint(100)), ldutils.Ptr("power")))

		require.NoError(t, repo.SetDidSettings(nil, ldutils.Ptr("power")))

		dailyCap, dialMode, err := repo.GetDidSettings()
		require.NoError(t, err)
		assert.Nil(t, dailyCap)
		assert.Equal(t, ldutils.Ptr("power"), dialMode)
	})

	t.Run("keeps the other settings, and they keep the did settings", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		pipeline := savePipeline(t, repo, "pipeline-1")
		stage := saveStage(t, repo, pipeline, "stage-1")
		require.NoError(t, repo.SetDispositionField("field-1"))
		require.NoError(t, repo.SetNewLeadsStage(stage.ID))

		require.NoError(t, repo.SetDidSettings(ldutils.Ptr(uint(100)), ldutils.Ptr("power")))
		require.NoError(t, repo.SetDispositionField("field-2"))

		field, err := repo.GetDispositionField()
		require.NoError(t, err)
		assert.Equal(t, "field-2", field)
		found, err := repo.GetNewLeadsStage()
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.Equal(t, stage.ID, found.ID)
		dailyCap, dialMode, err := repo.GetDidSettings()
		require.NoError(t, err)
		assert.Equal(t, ldutils.Ptr(uint(100)), dailyCap)
		assert.Equal(t, ldutils.Ptr("power"), dialMode)
	})

	t.Run("a dial mode longer than the column", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		err := repo.SetDidSettings(nil, ldutils.Ptr(strings.Repeat("m", 51)))
		assert.Error(t, err)
		dailyCap, dialMode, err := repo.GetDidSettings()
		require.NoError(t, err)
		assert.Nil(t, dailyCap)
		assert.Nil(t, dialMode)
	})
}
