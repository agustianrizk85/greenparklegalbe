package repository

import (
	"greenpark/legalpermit/internal/auth"
	"greenpark/legalpermit/internal/domain"
)

// seedUsers creates the department accounts: the CEO overview account, the head
// of department (Kadep Legal), and the legal / permit staff (PIC). Change these
// in any real deployment.
//
// Defaults: ceo/ceo123, kadep/kadep123, legal1/legal1123, legal2/legal2123,
// legal3/legal3123.
func seedUsers() map[string]domain.User {
	return map[string]domain.User{
		"ceo":    mustUser("ceo", "Direktur Utama", domain.RoleCEO, "ceo123"),
		"kadep":  mustUser("kadep", "Kepala Departemen Legal & Perizinan", domain.RoleKadep, "kadep123"),
		"legal1": mustUser("legal1", "Legal Staff 1 (Lahan & Pajak)", domain.RoleLegalPermit, "legal1123"),
		"legal2": mustUser("legal2", "Legal Staff 2 (Perizinan)", domain.RoleLegalPermit, "legal2123"),
		"legal3": mustUser("legal3", "Legal Staff 3 (Splitzing & Akta)", domain.RoleLegalPermit, "legal3123"),
		// Email-keyed accounts matching the Greenpark SSO + unified dashboard's
		// "permit" division bridge (kadep@ / legal@ / dirops@). Passwords match
		// the SSO seed so the dashboard's token bridge succeeds.
		"kadep@greenpark.id":  mustUser("kadep@greenpark.id", "Kepala Dept. Legal", domain.RoleKadep, "kadep123"),
		"legal@greenpark.id":  mustUser("legal@greenpark.id", "Staf Legal Permit", domain.RoleLegalPermit, "legal123"),
		"dirops@greenpark.id": mustUser("dirops@greenpark.id", "Direktur Operasional", domain.RoleCEO, "dirops123"),
	}
}

func mustUser(username, name, role, password string) domain.User {
	hash, salt, err := auth.HashPassword(password)
	if err != nil {
		panic("seed user " + username + ": " + err.Error())
	}
	return domain.User{Username: username, Name: name, Role: role, Salt: salt, PasswordHash: hash}
}
