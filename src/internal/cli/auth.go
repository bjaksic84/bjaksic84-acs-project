package cli

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/auth"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/github"
)

// defaultClientID is the OAuth app's client id (docs/DECISIONS.md, Q4). The
// FLAGWIRE_GITHUB_CLIENT_ID environment variable takes precedence when set
// (spec 7.4).
var defaultClientID = "Ov23lisKajwjYEp8f5xe"

const authUsage = "usage: flagwire auth login github [--token-stdin] [--with-gh] | flagwire auth status | flagwire auth logout github"

// authCommand registers the auth command (spec 7.4). It manages the GitHub
// credential that pr uses; it reads no Go module, so it needs no --dir.
func authCommand() command {
	return command{
		name:  "auth",
		desc:  "manage the GitHub credential used by pr",
		flags: authFlags,
		run:   runAuth,
	}
}

// authFlags registers auth's flags (spec 7.4).
func authFlags(fs *flag.FlagSet) {
	fs.Bool("token-stdin", false, "read the token from the first line of stdin")
	fs.Bool("with-gh", false, "take the token from gh auth token")
}

// runAuth dispatches the three auth forms (spec 7.4):
// `login github [--token-stdin] [--with-gh]`, `status` and `logout github`.
// Anything else is a usage error (exit 2).
func runAuth(fs *flag.FlagSet, args []string) int {
	switch {
	case len(args) == 0:
		return failf(ExitUsage, "%s", authUsage)
	case args[0] == "login":
		if len(args) != 2 || args[1] != "github" {
			return failf(ExitUsage, "%s", authUsage)
		}
		return runAuthLogin(fs)
	case args[0] == "status":
		if len(args) != 1 {
			return failf(ExitUsage, "%s", authUsage)
		}
		return runAuthStatus()
	case args[0] == "logout":
		if len(args) != 2 || args[1] != "github" {
			return failf(ExitUsage, "%s", authUsage)
		}
		return runAuthLogout()
	default:
		return failf(ExitUsage, "%s", authUsage)
	}
}

// runAuthLogin obtains a GitHub token (--token-stdin, --with-gh or the
// device flow), checks it with GET /user and stores it on success (spec
// 7.4). A rejected token is never stored.
func runAuthLogin(fs *flag.FlagSet) int {
	tokenStdin := fs.Lookup("token-stdin").Value.String() == "true"
	withGh := fs.Lookup("with-gh").Value.String() == "true"
	if tokenStdin && withGh {
		return failf(ExitUsage, "use only one of --token-stdin or --with-gh")
	}

	var token string
	switch {
	case tokenStdin:
		line, err := firstStdinLine()
		if err != nil {
			return failf(ExitFail, "read stdin: %v", err)
		}
		token = strings.TrimSpace(line)
		if token == "" {
			return failf(ExitFail, "no token on stdin")
		}
	case withGh:
		token, err := ghAuthToken()
		if err != nil {
			return failf(ExitFail, "gh auth token: %v", err)
		}
		return loginWithToken(token)
	default:
		clientID := os.Getenv("FLAGWIRE_GITHUB_CLIENT_ID")
		if clientID == "" {
			clientID = defaultClientID
		}
		if clientID == "" {
			return failf(ExitFail, "no GitHub OAuth client id; set FLAGWIRE_GITHUB_CLIENT_ID, or use --token-stdin or --with-gh")
		}
		return runDeviceFlow(clientID)
	}
	return loginWithToken(token)
}

// runDeviceFlow runs the OAuth device flow (spec 7.4): it asks GitHub for a
// one-time code, shows it, polls until an access token comes, and logs in
// with it. The OAuth base is FLAGWIRE_GITHUB_OAUTH_URL, default
// https://github.com.
func runDeviceFlow(clientID string) int {
	oauthURL := os.Getenv("FLAGWIRE_GITHUB_OAUTH_URL")
	if oauthURL == "" {
		oauthURL = "https://github.com"
	}
	dc, err := github.RequestDeviceCode(oauthURL, clientID)
	if err != nil {
		return failf(ExitFail, "request device code: %v", err)
	}
	fmt.Printf("First copy your one-time code: %s\n", dc.UserCode)
	fmt.Printf("Then open %s\n", dc.VerificationURI)
	token, err := github.PollToken(oauthURL, clientID, dc)
	if err != nil {
		return failf(ExitFail, "device flow: %v", err)
	}
	return loginWithToken(token)
}

// firstStdinLine reads the first line of stdin (spec 7.4).
func firstStdinLine() (string, error) {
	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() {
		return "", sc.Err()
	}
	return sc.Text(), nil
}

// ghAuthToken takes the token from `gh auth token` (spec 7.4). It runs the
// command without a shell and trims the output; a failing gh comes back as
// an error carrying its stderr.
func ghAuthToken() (string, error) {
	cmd := exec.Command("gh", "auth", "token")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(errb.String()))
	}
	tok := strings.TrimSpace(out.String())
	if tok == "" {
		return "", errors.New("no token printed")
	}
	return tok, nil
}

// loginWithToken checks the token with GET <api>/user and stores it on
// success (spec 7.4). The API base is FLAGWIRE_GITHUB_API_URL, default
// https://api.github.com.
func loginWithToken(token string) int {
	apiURL := os.Getenv("FLAGWIRE_GITHUB_API_URL")
	if apiURL == "" {
		apiURL = "https://api.github.com"
	}
	login, err := github.New(token, apiURL).User()
	if err != nil {
		if errors.Is(err, github.ErrUnauthorized) {
			return failf(ExitFail, "github rejected the token")
		}
		return failf(ExitFail, "%v", err)
	}
	if err := auth.Save(auth.Cred{Token: token, Login: login}); err != nil {
		return failf(ExitFail, "store credential: %v", err)
	}
	fmt.Printf("logged in to github as %s\n", login)
	return ExitOK
}

// runAuthStatus prints the credential state (spec 7.4). A token in
// FLAGWIRE_GITHUB_TOKEN shadows the stored one; storage that cannot be
// read is a failure, never "not logged in".
func runAuthStatus() int {
	if os.Getenv("FLAGWIRE_GITHUB_TOKEN") != "" {
		fmt.Println("github: using FLAGWIRE_GITHUB_TOKEN")
		return ExitOK
	}
	cred, ok, err := auth.Load()
	if err != nil {
		return failf(ExitFail, "read stored credential: %v", err)
	}
	if !ok {
		fmt.Println("github: not logged in")
		return ExitOK
	}
	fmt.Printf("github: logged in as %s\n", cred.Login)
	return ExitOK
}

// runAuthLogout deletes the stored credential (spec 7.4); it succeeds even
// when nothing is stored.
func runAuthLogout() int {
	if err := auth.Delete(); err != nil {
		return failf(ExitFail, "delete stored credential: %v", err)
	}
	fmt.Println("logged out of github")
	return ExitOK
}
