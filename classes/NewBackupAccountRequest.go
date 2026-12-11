package classes

type NewBackupAccountRequest struct {
	AccountID     string "json:\"accountId\""     // Account ID (different from UserID)
	GJP2          string "json:\"gjp2\""          // Player's account password encoded
	GameVersion   int16  "json:\"gameVersion\""   // Release version number ("22" for 2.2)
	BinaryVersion int16  "json:\"BinaryVersion\"" // Small release version number ("51" for 2.209)
	UDID          string "json:\"udid\""          // Unique Device IDentifier (no idea yet what it is, but helps diffirenciating (un)-registered accounts?)
	UUID          string "json:\"uuid\""          // Unique User IDentifier (self explanatory)
	DVS           int8   "json:\"dvs\""           // Which device the user currently plays on
	SaveData      any    "json:\"saveData\""      // gzip compressed saved data (CCGameManager.dat)
	Secret        string "json:\"secret\""        // Obfuscated secret to confirm sending from offical GD Client
}
