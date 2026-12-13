package irc

// Numeric replies. Err* are error replies sent to clients, not Go errors.
const (
	RplWelcome  = "001"
	RplYourHost = "002"
	RplCreated  = "003"
	RplMyInfo   = "004"
	RplISupport = "005"

	RplWhoisUser     = "311"
	RplWhoisServer   = "312"
	RplEndOfWho      = "315"
	RplWhoisIdle     = "317"
	RplEndOfWhois    = "318"
	RplWhoisChannels = "319"
	RplListStart     = "321"
	RplList          = "322"
	RplListEnd       = "323"

	RplNoTopic      = "331"
	RplTopic        = "332"
	RplTopicWhoTime = "333"
	RplNamReply     = "353"
	RplEndOfNames   = "366"
	RplWhoReply     = "352"
	RplMotd         = "372"
	RplMotdStart    = "375"
	RplEndOfMotd    = "376"

	ErrNoSuchNick       = "401"
	ErrNoSuchChannel    = "403"
	ErrCannotSendToChan = "404"

	ErrNoOrigin          = "409"
	ErrInvalidCapCmd     = "410"
	ErrNoRecipient       = "411"
	ErrNoTextToSend      = "412"
	ErrUnknownCommand    = "421"
	ErrNoMotd            = "422"
	ErrNoNicknameGiven   = "431"
	ErrErroneousNickname = "432"
	ErrNicknameInUse     = "433"
	ErrNotOnChannel      = "442"
	ErrNotRegistered     = "451"
	ErrNeedMoreParams    = "461"
	ErrAlreadyRegistered = "462"
	ErrInvalidUsername   = "468"
)
