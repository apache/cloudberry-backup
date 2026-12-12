/*
Licensed to the Apache Software Foundation (ASF) under one
or more contributor license agreements.  See the NOTICE file
distributed with this work for additional information
regarding copyright ownership.  The ASF licenses this file
to you under the Apache License, Version 2.0 (the
"License"); you may not use this file except in compliance
with the License.  You may obtain a copy of the License at

  http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing,
software distributed under the License is distributed on an
"AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
KIND, either express or implied.  See the License for the
specific language governing permissions and limitations
under the License.
*/

package backup

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("orderRoleMembers", func() {
	const roleOID = 20000
	const firstDelegateOID = 20001
	const secondDelegateOID = 20002
	const memberOID = 20003

	grant := func(member, grantor string, memberOID, grantorOID uint32, isAdmin bool) roleMemberRow {
		return roleMemberRow{
			RoleMember: RoleMember{Role: "team", Member: member, Grantor: grantor, IsAdmin: isAdmin},
			RoleOID:    roleOID,
			MemberOID:  memberOID,
			GrantorOID: grantorOID,
		}
	}
	first := grant("z_delegate", "gpadmin", firstDelegateOID, bootstrapSuperuserOID, true)
	second := grant("y_delegate", "z_delegate", secondDelegateOID, firstDelegateOID, true)
	last := grant("a_member", "y_delegate", memberOID, secondDelegateOID, false)
	independent := grant("a_member", "gpadmin", memberOID, bootstrapSuperuserOID, false)

	It("puts each ADMIN OPTION grant before the grants that depend on it", func() {
		members, err := orderRoleMembers([]roleMemberRow{last, second, first})
		Expect(err).NotTo(HaveOccurred())
		Expect(members).To(Equal([]RoleMember{first.RoleMember, second.RoleMember, last.RoleMember}))
	})
	It("preserves different grantors for the same membership", func() {
		members, err := orderRoleMembers([]roleMemberRow{independent, last, second, first})
		Expect(err).NotTo(HaveOccurred())
		Expect(members).To(Equal([]RoleMember{independent.RoleMember, first.RoleMember, second.RoleMember, last.RoleMember}))
	})
	It("requires ADMIN OPTION on the role being granted", func() {
		otherRole := first
		otherRole.Role, otherRole.RoleOID = "other_team", roleOID-1
		_, err := orderRoleMembers([]roleMemberRow{otherRole, second})
		Expect(err).To(MatchError(ContainSubstring("could not order grants for role team: grantor z_delegate")))
	})
})
