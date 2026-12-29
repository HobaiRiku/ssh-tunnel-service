package config

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Tunnels may carry extra ssh arguments (Tunnel.SSHOptions). They end up on the
// command line of a process the service owns, so only options on the allow-list
// below are accepted: connection tuning, algorithm selection and additional TCP
// forwards. Everything else is refused — including options added by future ssh
// releases, which is why this is an allow-list and not a deny-list.
//
// These checks are deliberately not part of Validate: an existing config that
// uses a refused option must still load, so that only the affected tunnel fails.
// They run when a definition is written (Registry) and again right before ssh is
// started (Manager).

var (
	// optionValue covers numbers, yes/no, durations and algorithm lists. It has
	// no path separators, quotes, escapes or expansion characters.
	optionValue = regexp.MustCompile(`^[A-Za-z0-9@.,:+^*_=-]+( [A-Za-z0-9@.,:+^*_=-]+)*$`)
	// forwardValue is a TCP forward: "[bind:]port:host:port", or the two-part
	// "[bind:]port host:port" spelling config keywords use. Socket paths are out.
	forwardValue = regexp.MustCompile(`^[A-Za-z0-9.:_*%\[\]-]+( [A-Za-z0-9.:_%\[\]-]+)?$`)
	// addressValue is a local address or interface name, zone included.
	addressValue = regexp.MustCompile(`^[A-Za-z0-9.:_%-]+$`)

	optionAssignment = regexp.MustCompile(`^[ \t]*([A-Za-z0-9]+)(?:[ \t]*=[ \t]*|[ \t]+)(.*?)[ \t]*$`)
)

// literal accepts exactly the given values (case-insensitively).
func literal(values ...string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)^(` + strings.Join(values, "|") + `)$`)
}

// allowedSSHKeywords maps a lower-case `-o` keyword to the values it may take.
var allowedSSHKeywords = map[string]*regexp.Regexp{
	// Connection behaviour.
	"addressfamily":           optionValue,
	"bindaddress":             addressValue,
	"bindinterface":           addressValue,
	"compression":             optionValue,
	"connectionattempts":      optionValue,
	"connecttimeout":          optionValue,
	"exitonforwardfailure":    optionValue,
	"gatewayports":            optionValue,
	"ipqos":                   optionValue,
	"loglevel":                optionValue,
	"rekeylimit":              optionValue,
	"serveralivecountmax":     optionValue,
	"serveraliveinterval":     optionValue,
	"tcpkeepalive":            optionValue,
	"batchmode":               optionValue,
	"numberofpasswordprompts": optionValue,

	// Algorithms.
	"casignaturealgorithms":    optionValue,
	"ciphers":                  optionValue,
	"fingerprinthash":          optionValue,
	"hostkeyalgorithms":        optionValue,
	"kexalgorithms":            optionValue,
	"macs":                     optionValue,
	"pubkeyacceptedalgorithms": optionValue,
	"pubkeyacceptedkeytypes":   optionValue,
	"requiredrsasize":          optionValue,

	// Authentication. The service passes its own values for the ones it manages
	// first, and ssh keeps the first value it sees.
	"gssapiauthentication":            literal("no"),
	"identitiesonly":                  optionValue,
	"kbdinteractiveauthentication":    optionValue,
	"challengeresponseauthentication": optionValue,
	"passwordauthentication":          optionValue,
	"preferredauthentications":        optionValue,
	"pubkeyauthentication":            optionValue,

	// Host-key checking. app.ssh_host_key_policy and the managed known_hosts
	// apply to every tunnel alike, so a single tunnel may ask for more checking
	// but not for less, and may not change what the shared file says.
	// HostKeyAlias and GlobalKnownHostsFile are absent for that reason: ssh would
	// apply them on top of the service's own options.
	"checkhostip":           literal("yes"),
	"hashknownhosts":        optionValue,
	"stricthostkeychecking": literal("yes"),
	"updatehostkeys":        literal("no"),
	"verifyhostkeydns":      literal("no"),
	// No effect, since the service's own value comes first; common in copied
	// commands.
	"userknownhostsfile": literal("/dev/null", "none"),

	// Accepted only in their "off" form, which is common in copied commands.
	"controlmaster": literal("no"),
	"controlpath":   literal("none"),

	// Additional TCP forwards over the same connection.
	"dynamicforward": forwardValue,
	"localforward":   forwardValue,
	"remoteforward":  forwardValue,
}

// allowedSSHFlags are the single-letter options without an argument.
const allowedSSHFlags = "46CTNagknqvx"

// allowedSSHArgFlags are the single-letter options that take an argument.
// `-o` is handled separately.
var allowedSSHArgFlags = map[rune]*regexp.Regexp{
	'B': addressValue,
	'b': addressValue,
	'c': optionValue,
	'm': optionValue,
	'D': forwardValue,
	'L': forwardValue,
	'R': forwardValue,
}

// ValidateSSHOptions checks extra ssh arguments against the allow-list. It reads
// them the way ssh does: options may be clustered ("-4C"), and an argument may be
// attached to its flag ("-oX=y") or be the next element ("-o", "X=y").
func ValidateSSHOptions(options []string) error {
	for i := 0; i < len(options); i++ {
		arg := options[i]
		if len(arg) < 2 || arg[0] != '-' || arg == "--" {
			return fmt.Errorf("ssh option %q is not allowed: expected an option starting with '-'", arg)
		}
		flags := []rune(arg[1:])
		for j, flag := range flags {
			if strings.ContainsRune(allowedSSHFlags, flag) {
				continue
			}
			pattern, takesValue := allowedSSHArgFlags[flag]
			if flag != 'o' && !takesValue {
				return fmt.Errorf("ssh option \"-%c\" is not allowed for tunnels", flag)
			}
			// The rest of this element is the value; if there is none, the next
			// element is.
			value := string(flags[j+1:])
			if value == "" {
				i++
				if i >= len(options) {
					return fmt.Errorf("ssh option \"-%c\" needs a value", flag)
				}
				value = options[i]
			}
			if flag == 'o' {
				if err := validateSSHKeyword(value); err != nil {
					return err
				}
				break
			}
			if !pattern.MatchString(value) {
				return fmt.Errorf("ssh option \"-%c\" has an unsupported value %q", flag, value)
			}
			break
		}
	}
	return nil
}

func validateSSHKeyword(assignment string) error {
	m := optionAssignment.FindStringSubmatch(assignment)
	if m == nil {
		return fmt.Errorf("ssh option \"-o %s\" is not allowed: expected Keyword=value", assignment)
	}
	keyword, value := m[1], m[2]
	pattern, ok := allowedSSHKeywords[strings.ToLower(keyword)]
	if !ok {
		return fmt.Errorf("ssh option %q is not allowed for tunnels", keyword)
	}
	if !pattern.MatchString(value) {
		return fmt.Errorf("ssh option %q has an unsupported value %q", keyword, value)
	}
	return nil
}

// ValidateRemoteTarget checks that a remote's user and host form a plain
// destination argument. The rules follow the ones ssh applies to command-line
// destinations, so logins such as "DOMAIN\user" or "user@realm" keep working.
func ValidateRemoteTarget(r Remote) error {
	if err := validateTargetPart("user", r.User, "'`\";&<>|(){}"); err != nil {
		return err
	}
	if strings.HasPrefix(strings.ToLower(r.User), "ssh://") {
		return fmt.Errorf("user %q must be a login name, not a URL", r.User)
	}
	if strings.HasSuffix(r.User, `\`) {
		return fmt.Errorf("user %q must not end with a backslash", r.User)
	}
	return validateTargetPart("host", r.Host, "'`\"$\\;&<>|(){}@/")
}

func validateTargetPart(field, value, forbidden string) error {
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if value[0] == '-' {
		return fmt.Errorf("%s %q must not start with '-'", field, value)
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(forbidden, r) {
			return fmt.Errorf("%s %q contains an unsupported character", field, value)
		}
	}
	return nil
}

// ValidateTunnelLaunch checks the parts of a tunnel that reach the ssh command
// line: its forward addresses and its extra options.
func ValidateTunnelLaunch(t Tunnel) error {
	addresses := []struct{ field, value string }{
		{"bind_address", t.BindAddress},
		{"target_host", t.TargetHost},
	}
	for _, a := range addresses {
		if a.value == "" {
			continue // Validate and ApplyDefaults own the empty cases.
		}
		if err := validateTargetPart(a.field, a.value, "'`\"$\\;&<>|(){}@/"); err != nil {
			return err
		}
	}
	return ValidateSSHOptions(t.SSHOptions)
}
