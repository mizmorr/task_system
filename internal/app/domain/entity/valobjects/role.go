package valobjects

import "errors"

type TeamRole string

const (
	TeamRoleMember  TeamRole = "member"
	TeamRoleManager TeamRole = "manager"
	TeamRoleAdmin   TeamRole = "admin"
)

var ErrInvalidTeamRole = errors.New("invalid team role: must be one of member, manager, admin")

var teamRoleWeight = map[TeamRole]int{
	TeamRoleMember:  1,
	TeamRoleManager: 2,
	TeamRoleAdmin:   3,
}

func NewTeamRole(s string) (TeamRole, error) {
	switch TeamRole(s) {
	case TeamRoleMember, TeamRoleManager, TeamRoleAdmin:
		return TeamRole(s), nil
	default:
		return "", ErrInvalidTeamRole
	}
}

func (r TeamRole) String() string {
	return string(r)
}

func (r TeamRole) AtLeast(min TeamRole) bool {
	return teamRoleWeight[r] >= teamRoleWeight[min]
}

func (r TeamRole) CanManageMembers() bool {
	return r.AtLeast(TeamRoleManager)
}

func (r TeamRole) CanDeleteTeam() bool {
	return r == TeamRoleAdmin
}
