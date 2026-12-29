package config

import (
	"strings"
	"testing"
)

func TestValidateSSHOptionsAccepts(t *testing.T) {
	cases := [][]string{
		nil,
		{"-o", "ServerAliveInterval=30", "-o", "ServerAliveCountMax=3"},
		{"-oServerAliveInterval=30"},
		{"-o", "serveraliveinterval 30"},
		{"-o", "SERVERALIVEINTERVAL = 30"},
		{"-4C", "-q"},
		{"-4oConnectTimeout=5"},
		{"-c", "aes256-gcm@openssh.com"},
		{"-mhmac-sha2-256"},
		{"-o", "KexAlgorithms=+diffie-hellman-group14-sha1"},
		{"-o", "HostKeyAlgorithms=+ssh-rsa", "-o", "PubkeyAcceptedAlgorithms=+ssh-rsa"},
		{"-o", "RekeyLimit=1G 1h"},
		{"-o", "IPQoS=lowdelay throughput"},
		{"-o", "StrictHostKeyChecking=yes", "-o", "UserKnownHostsFile=/dev/null"},
		{"-o", "VerifyHostKeyDNS=no", "-o", "UpdateHostKeys=no", "-o", "CheckHostIP=yes"},
		{"-o", "ControlMaster=no", "-o", "ControlPath=none"},
		{"-L", "127.0.0.1:8080:db.internal:80"},
		{"-L[::1]:8080:[fe80::1]:80"},
		{"-R", "8080:localhost:80", "-D", "1080"},
		{"-o", "LocalForward=127.0.0.1:8080 db.internal:80"},
	}
	for _, options := range cases {
		if err := ValidateSSHOptions(options); err != nil {
			t.Errorf("ValidateSSHOptions(%q) = %v, want accepted", options, err)
		}
	}
}

func TestValidateSSHOptionsRejects(t *testing.T) {
	// Each keyword is tried in every spelling ssh understands.
	keywords := []string{
		"ProxyCommand", "ProxyJump", "ProxyUseFdpass", "LocalCommand", "PermitLocalCommand",
		"KnownHostsCommand", "RemoteCommand", "PKCS11Provider", "SecurityKeyProvider",
		"Include", "Match", "Host", "IdentityFile", "CertificateFile", "IdentityAgent",
		"ForwardAgent", "XAuthLocation", "ForwardX11", "RevokedHostKeys", "SetEnv", "SendEnv",
		"Tunnel", "TunnelDevice", "ControlPersist", "StreamLocalBindUnlink", "EnableSSHKeysign",
		"AddKeysToAgent", "UseKeychain", "StdinNull", "ForkAfterAuthentication", "SessionType",
		"SmartcardDevice", "Hostname", "User", "Port", "ClearAllForwardings", "SomeFutureOption",
		"HostKeyAlias", "GlobalKnownHostsFile", "NoHostAuthenticationForLocalhost",
	}
	for _, k := range keywords {
		for _, options := range [][]string{
			{"-o", k + "=x"},
			{"-o", k + " x"},
			{"-o", "  " + k + "\t=\tx"},
			{"-o" + k + "=x"},
			{"-o " + k + "=x"},
			{"-4o" + k + "=x"},
			{"-Cqo", k + "=x"},
			{"-o", strings.ToLower(k) + "=x"},
			{"-o", strings.ToUpper(k) + "=x"},
			{"-o", `"` + k + `" x`},
			{"-o", "ServerAliveInterval=30", "-o", k + "=x"},
		} {
			if err := ValidateSSHOptions(options); err == nil {
				t.Errorf("ValidateSSHOptions(%q) accepted, want rejected", options)
			}
		}
	}

	// Every short option that is not on the list, attached and separate.
	for _, f := range "AEFGIJKMOPQSVWXYefilpstwyz" {
		for _, options := range [][]string{
			{"-" + string(f), "x"}, {"-" + string(f) + "x"}, {"-4" + string(f), "x"},
		} {
			if err := ValidateSSHOptions(options); err == nil {
				t.Errorf("ValidateSSHOptions(%q) accepted, want rejected", options)
			}
		}
	}

	for name, options := range map[string][]string{
		"positional":              {"example.com"},
		"positional after flag":   {"-4", "example.com"},
		"empty element":           {""},
		"lone dash":               {"-"},
		"end of options":          {"--", "example.com"},
		"dangling -o":             {"-o"},
		"dangling -L":             {"-4L"},
		"no value":                {"-o", "Compression"},
		"empty value":             {"-o", "Compression="},
		"newline in value":        {"-o", "Compression=yes\nHostname=x"},
		"trailing newline":        {"-o", "Compression=yes\n"},
		"newline before keyword":  {"-o", "\nCompression=yes"},
		"quoted value":            {"-o", `Compression="yes"`},
		"known hosts path":        {"-o", "UserKnownHostsFile=/tmp/x"},
		"known hosts second path": {"-o", "UserKnownHostsFile=/dev/null /tmp/x"},
		"control path":            {"-o", "ControlPath=/tmp/x"},
		"control master":          {"-o", "ControlMaster=auto"},
		"socket local forward":    {"-L", "8080:/run/x.sock"},
		"socket listen":           {"-L", "/tmp/x.sock:localhost:80"},
		"socket remote forward":   {"-R8080:/run/x.sock"},
		"socket keyword forward":  {"-o", "RemoteForward=8080 /run/x.sock"},
		"env in forward":          {"-o", "LocalForward=8080 ${X}"},
		"token in value":          {"-o", "BindInterface=%{h}"},
		"host key check off":      {"-o", "StrictHostKeyChecking=no"},
		"host key check off 2":    {"-oStrictHostKeyChecking off"},
		"host key accept-new":     {"-o", "StrictHostKeyChecking=accept-new"},
		"global known hosts":      {"-o", "GlobalKnownHostsFile=/dev/null"},
		"host key from dns":       {"-o", "VerifyHostKeyDNS=yes"},
		"host key from dns ask":   {"-o", "VerifyHostKeyDNS=ask"},
		"learn host keys":         {"-o", "UpdateHostKeys=yes"},
		"no host ip check":        {"-o", "CheckHostIP=no"},
	} {
		if err := ValidateSSHOptions(options); err == nil {
			t.Errorf("%s: ValidateSSHOptions(%q) accepted, want rejected", name, options)
		}
	}
}

func TestValidateRemoteTarget(t *testing.T) {
	for _, r := range []Remote{
		{User: "ubuntu", Host: "ssh.example.com"},
		{User: `CORP\alice`, Host: "10.0.0.5"},
		{User: "first.last+ci", Host: "fe80::1%en0"},
		{User: "alice@corp", Host: "bastion"},
		{User: "用户", Host: "host_name"},
	} {
		if err := ValidateRemoteTarget(r); err != nil {
			t.Errorf("ValidateRemoteTarget(%+v) = %v, want accepted", r, err)
		}
	}
	for _, r := range []Remote{
		{User: "-oX=y", Host: "h"}, {User: "u", Host: "-oX=y"}, {User: "u", Host: "a b"},
		{User: "u x", Host: "h"}, {User: "u", Host: "h\n"}, {User: "u", Host: "$(x)"},
		{User: "u`x`", Host: "h"}, {User: "u", Host: "x@h"},
		{User: `u\`, Host: "h"}, {User: "ssh://u", Host: "h"}, {User: "", Host: "h"}, {User: "u", Host: ""},
	} {
		if err := ValidateRemoteTarget(r); err == nil {
			t.Errorf("ValidateRemoteTarget(%+v) accepted, want rejected", r)
		}
	}
}

func TestValidateTunnelLaunchAddresses(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "0.0.0.0", "*", "localhost", "::1", "[::1]", "db-1.internal"} {
		if err := ValidateTunnelLaunch(Tunnel{BindAddress: addr, TargetHost: "x"}); err != nil {
			t.Errorf("bind_address %q: %v", addr, err)
		}
	}
	for _, addr := range []string{"-x", "a b", "/run/x.sock", "a\nb", "${X}"} {
		if ValidateTunnelLaunch(Tunnel{BindAddress: addr, TargetHost: "x"}) == nil {
			t.Errorf("bind_address %q accepted", addr)
		}
		if ValidateTunnelLaunch(Tunnel{BindAddress: "127.0.0.1", TargetHost: addr}) == nil {
			t.Errorf("target_host %q accepted", addr)
		}
	}
}

// A config that predates the allow-list must still load; only the tunnel is
// refused, when it is launched.
func TestValidateKeepsLoadingRefusedOptions(t *testing.T) {
	cfg := &Config{
		Remotes: []Remote{{Name: "r", Host: "h", Port: 22, User: "u"}},
		Tunnels: []Tunnel{{Name: "t", Remote: "r", Direction: DirectionLocal, BindAddress: "127.0.0.1",
			BindPort: 1, TargetHost: "x", TargetPort: 2, SSHOptions: []string{"-F", "x"}}},
	}
	if err := Validate(cfg); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
	if ValidateTunnelLaunch(cfg.Tunnels[0]) == nil {
		t.Fatal("ValidateTunnelLaunch accepted a refused option")
	}
}
