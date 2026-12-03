package ldtenant_test

import (
	ldconn "ld-backend/internal/impl/back/db/conn"
	ldtenant "ld-backend/internal/impl/back/db/tenant"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func testDidGroups(t *testing.T, d ldconn.TestDriver) {
	newUser := func(t *testing.T, repo ldtenant.TestRepo, ghlId string) *ldspec.DbUser {
		t.Helper()
		user := &ldspec.DbUser{GHLId: &ghlId, UserName: ldutils.Ptr("User " + ghlId)}
		require.NoError(t, repo.SaveUser(user))
		return user
	}
	newDid := func(t *testing.T, repo ldtenant.TestRepo, number string) {
		t.Helper()
		_, err := repo.FindOrCreateDid(&number, true)
		require.NoError(t, err)
	}

	t.Run("creates groups and finds them by name with their user", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		user := newUser(t, repo, "user-1")
		west := &ldspec.DbDidGroup{Name: "West"}
		east := &ldspec.DbDidGroup{Name: "East", UserId: &user.ID}
		require.NoError(t, repo.SaveDidGroup(west))
		require.NoError(t, repo.SaveDidGroup(east))
		assert.NotZero(t, west.ID)

		groups, err := repo.FindDidGroups()
		require.NoError(t, err)
		require.Len(t, groups, 2)
		assert.Equal(t, "East", groups[0].Name)
		require.NotNil(t, groups[0].User)
		assert.Equal(t, "User user-1", *groups[0].User.UserName)
		assert.Equal(t, "West", groups[1].Name)
		assert.Nil(t, groups[1].User)
	})

	t.Run("updates the name and the user, also to none", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		user := newUser(t, repo, "user-1")
		group := &ldspec.DbDidGroup{Name: "East", UserId: &user.ID}
		require.NoError(t, repo.SaveDidGroup(group))

		require.NoError(t, repo.SaveDidGroup(&ldspec.DbDidGroup{Model: gorm.Model{ID: group.ID}, Name: "North"}))

		saved, err := repo.FindDidGroup(group.ID)
		require.NoError(t, err)
		assert.Equal(t, "North", saved.Name)
		assert.Nil(t, saved.UserId)
		assert.Nil(t, saved.User)
	})

	t.Run("rejects an unknown group or user", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		err := repo.SaveDidGroup(&ldspec.DbDidGroup{Model: gorm.Model{ID: 999}, Name: "East"})
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
		err = repo.SaveDidGroup(&ldspec.DbDidGroup{Name: "East", UserId: ldutils.Ptr(uint(999))})
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
		err = repo.SaveDidGroup(&ldspec.DbDidGroup{})
		assert.Error(t, err, "a group needs a name")

		groups, err := repo.FindDidGroups()
		require.NoError(t, err)
		assert.Empty(t, groups)
	})

	t.Run("the name is trimmed and unique, ignoring case", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		east := &ldspec.DbDidGroup{Name: "  East "}
		require.NoError(t, repo.SaveDidGroup(east))
		assert.Equal(t, "East", east.Name)

		err := repo.SaveDidGroup(&ldspec.DbDidGroup{Name: "east"})
		assert.ErrorIs(t, err, ldspec.ErrDidGroupExists)

		west := &ldspec.DbDidGroup{Name: "West"}
		require.NoError(t, repo.SaveDidGroup(west))
		err = repo.SaveDidGroup(&ldspec.DbDidGroup{Model: gorm.Model{ID: west.ID}, Name: "EAST"})
		assert.ErrorIs(t, err, ldspec.ErrDidGroupExists, "a group is not renamed to the name of another")

		require.NoError(t, repo.SaveDidGroup(&ldspec.DbDidGroup{Model: gorm.Model{ID: east.ID}, Name: "EAST"}),
			"a group keeps its own name, in another case")
		groups, err := repo.FindDidGroups()
		require.NoError(t, err)
		require.Len(t, groups, 2)
		assert.Equal(t, "EAST", groups[0].Name)
		assert.Equal(t, "West", groups[1].Name)
	})

	t.Run("the name of a deleted group can be used again", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		east := &ldspec.DbDidGroup{Name: "East"}
		require.NoError(t, repo.SaveDidGroup(east))
		require.NoError(t, repo.DeleteDidGroup(east.ID))

		require.NoError(t, repo.SaveDidGroup(&ldspec.DbDidGroup{Name: "East"}))
	})

	t.Run("the dids are found with their group", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		user := newUser(t, repo, "user-1")
		group := &ldspec.DbDidGroup{Name: "East", UserId: &user.ID}
		require.NoError(t, repo.SaveDidGroup(group))
		newDid(t, repo, "15550000001")
		newDid(t, repo, "15550000002")

		updated, err := repo.SetDidGroup("15550000001", &group.ID)
		require.NoError(t, err)
		assert.True(t, updated)

		did, err := repo.FindDid("15550000001")
		require.NoError(t, err)
		require.NotNil(t, did.Group)
		assert.Equal(t, "East", did.Group.Name)
		require.NotNil(t, did.Group.User)
		assert.Equal(t, user.ID, did.Group.User.ID)

		for name, find := range map[string]func() ([]*ldspec.DbDid, error){
			"all":     repo.FindAllDids,
			"enabled": repo.FindEnabledDids,
		} {
			dids, err := find()
			require.NoError(t, err, name)
			groups := map[string]string{}
			for _, did := range dids {
				groups[did.DidNumber] = ""
				if did.Group != nil {
					groups[did.DidNumber] = did.Group.Name
				}
			}
			assert.Equal(t, map[string]string{"15550000001": "East", "15550000002": ""}, groups, name)
		}

		existing, err := repo.FindOrCreateDid(ldutils.Ptr("15550000001"), true)
		require.NoError(t, err)
		require.NotNil(t, existing.Group, "an existing did is returned with its group")

		updated, err = repo.SetDidGroup("15550000001", nil)
		require.NoError(t, err)
		assert.True(t, updated)
		did, err = repo.FindDid("15550000001")
		require.NoError(t, err)
		assert.Nil(t, did.GroupId)
		assert.Nil(t, did.Group)
	})

	t.Run("setting the group keeps the rest of the did", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		user := newUser(t, repo, "user-1")
		group := &ldspec.DbDidGroup{Name: "East"}
		require.NoError(t, repo.SaveDidGroup(group))
		newDid(t, repo, "15550000001")
		locked, err := repo.LockDid("15550000001", "lock-1", "node-1", user.ID)
		require.NoError(t, err)
		require.True(t, locked)

		_, err = repo.SetDidGroup("15550000001", &group.ID)
		require.NoError(t, err)

		did, err := repo.FindDid("15550000001")
		require.NoError(t, err)
		assert.Equal(t, ldutils.Ptr(true), did.Enabled)
		assert.Equal(t, &user.ID, did.LockUserId, "the lock is kept")
	})

	t.Run("an unknown did or group", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		group := &ldspec.DbDidGroup{Name: "East"}
		require.NoError(t, repo.SaveDidGroup(group))
		newDid(t, repo, "15550000001")

		updated, err := repo.SetDidGroup("15559999999", &group.ID)
		require.NoError(t, err)
		assert.False(t, updated)

		_, err = repo.SetDidGroup("15550000001", ldutils.Ptr(uint(999)))
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
		did, err := repo.FindDid("15550000001")
		require.NoError(t, err)
		assert.Nil(t, did.GroupId)
	})

	t.Run("deleting a group removes its dids from it", func(t *testing.T) {
		repo := ldtenant.NewTestRepo(t, d)
		group := &ldspec.DbDidGroup{Name: "East"}
		require.NoError(t, repo.SaveDidGroup(group))
		newDid(t, repo, "15550000001")
		_, err := repo.SetDidGroup("15550000001", &group.ID)
		require.NoError(t, err)

		require.NoError(t, repo.DeleteDidGroup(group.ID))

		did, err := repo.FindDid("15550000001")
		require.NoError(t, err)
		assert.Nil(t, did.GroupId)
		assert.Nil(t, did.Group)
		groups, err := repo.FindDidGroups()
		require.NoError(t, err)
		assert.Empty(t, groups)
		assert.ErrorIs(t, repo.DeleteDidGroup(group.ID), gorm.ErrRecordNotFound)
	})
}
