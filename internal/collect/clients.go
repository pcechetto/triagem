package collect

import (
	"bytes"
	"regexp"
	"strings"
)

// client is a program with an option for the password that does not have its name, so only the
// program tells what the option is: curl -u user:password, mysql -p<password>, redis-cli -a
// <password>, ldapsearch -w <password> and sshpass -p <password>. In other programs, -u is a
// user and -p is a port or a folder.
type client struct {
	// words: one of them is in every name.
	words []string
	name  *regexp.Regexp
	// option ends where the password starts. Its groups, if any, are the quote before the
	// option, the one that opens the value, and the user, with its colon.
	option *regexp.Regexp
	// item is the option with its value as one item of a command, and nameOnly without it.
	item, nameOnly *regexp.Regexp
	// user is the value when it comes in the next item.
	user *regexp.Regexp
	// other tells the values of the same option in another program of the same line.
	other *regexp.Regexp
	// between is what may come from the name, or from the last password, to the option. After
	// anything else, the option is of another program. Without it, only other tells that.
	between *regexp.Regexp
	// runs: the first item that is not an option is a program, with its own options.
	runs bool
}

const (
	curlShort = `-[#0-9BGIJLMNORSZafgijklnpqsv]*[uU]`
	curlLong  = `--(?:proxy-)?user`
	curlUser  = `(?:(` + quote + `)([^:"'\n]*:)|([^\s:"']*:))`
	// nextValue goes from an option to its value, in the next item of a list, and joinedValue
	// to one that may also come right after the option.
	nextValue   = `(?:` + quote + `[ \t]*,?[ \t]*` + quote + `|[ \t]+` + quoted + `)`
	joinedValue = `(?:` + quote + `[ \t]*,?[ \t]*` + quote + `|[ \t]*` + quoted + `)`
	listSpace   = `[\s"'\\,]`
	mysqlName   = `(?:mysql|mariadb)(?:dump|admin|check|import|show|slap|sh|pump|binlog|[_-]upgrade|-(?:dump|admin|check|import|show|slap|binlog))?`
)

var (
	clients = []client{
		{
			words:    []string{"curl"},
			name:     regexp.MustCompile(`\bcurl(?:\.exe)?[\s"'\\]`),
			option:   regexp.MustCompile(`(?:\s|(` + quote + `))(?:(?:` + curlShort + `[ \t]*|` + curlLong + `[ \t=]+)|(?:` + curlShort + `|` + curlLong + `)` + quote + `[ \t]*,?[ \t]*)` + curlUser),
			item:     regexp.MustCompile(`^(?:` + curlShort + `[ \t]*|` + curlLong + `=)[^:]*:(.+)$`),
			nameOnly: regexp.MustCompile(`^(?:` + curlShort + `|` + curlLong + `)$`),
			user:     regexp.MustCompile(`^[^:]*:(.+)$`),
			// The user and the group of docker run -u 1000:1000.
			other: regexp.MustCompile(`^\d+:\d+$`),
		},
		{
			words:  []string{"mysql", "mariadb"},
			name:   regexp.MustCompile(`\b` + mysqlName + `(?:\.exe)?[\s"'\\]`),
			option: regexp.MustCompile(`(?:(` + quote + `)-p|\s-p(` + quote + `)?)()()`),
			item:   regexp.MustCompile(`^-p(.+)$`),
			// docker run --name mysql -p3306:3306, mkdir -pv and -path=x.
			other: regexp.MustCompile(`^(?:(?:[\d.]+:)?\d+:\d+(?:/[a-z]+)?|[A-Za-z]{1,2}|(?:ath|ort|refix|rofile)=.*)$`),
		},
		{
			words:    []string{"redis-cli"},
			name:     regexp.MustCompile(`\bredis-cli(?:\.exe)?[\s"'\\]`),
			option:   regexp.MustCompile(`(?:\s|` + quote + `)-a` + nextValue),
			nameOnly: regexp.MustCompile(`^-a$`),
			user:     regexp.MustCompile(`^(.+)$`),
			other:    notOptionValue,
			between:  sameCommand,
		},
		{
			words:    []string{"ldap"},
			name:     regexp.MustCompile(`\bldap(?:search|modify|add|delete|compare|modrdn|passwd|whoami|exop)(?:\.exe)?[\s"'\\]`),
			option:   regexp.MustCompile(`(?:\s|` + quote + `)-w` + joinedValue),
			item:     regexp.MustCompile(`^-w(.+)$`),
			nameOnly: regexp.MustCompile(`^-w$`),
			user:     regexp.MustCompile(`^(.+)$`),
			other:    notOptionValue,
			between:  sameCommand,
		},
		{
			words:    []string{"sshpass"},
			name:     regexp.MustCompile(`\bsshpass[\s"'\\]`),
			option:   regexp.MustCompile(`(?:\s|` + quote + `)-p` + joinedValue),
			item:     regexp.MustCompile(`^-p(.+)$`),
			nameOnly: regexp.MustCompile(`^-p$`),
			user:     regexp.MustCompile(`^(.+)$`),
			other:    notOptionValue,
			// Only its own options: in sshpass -p <password> ssh -p 22, the second one is a port.
			between: regexp.MustCompile(`^(?:` + listSpace + `+-(?:v|P(?:` + listSpace + `*` + quote + `[^"'\n]*` + quote + `|` + listSpace + `*[^\s"'\\,]+)))*` + listSpace + `*$`),
			runs:    true,
		},
	}
	// sameCommand has no |, ; or && outside quotes: redis-cli ping; ls -a /data.
	sameCommand = regexp.MustCompile(`^(?:` + quote + `[^"'\n]*` + quote + `|\\\r?\n|&[^&]|[^|;&\n])*$`)
	// programPath is the name of a program alone, as the first item of a command.
	programPath = regexp.MustCompile(`^(?:.*[/\\])?([\w.-]+)$`)
	// afterText: the quote before it closed the command, as in "mysql -p" failed.
	afterText = regexp.MustCompile(`^[\s,;:.)\]}]`)
)

// clientWords has a bit for each of the clients.
var clientWords = func() *wordSet {
	all := map[words][]string{}
	for i, c := range clients {
		all[1<<i] = c.words
	}
	return newWordSet(all)
}()

// maskClients masks the passwords in the commands of the clients. A command of a script may
// go on in the next line, after a backslash.
func maskClients(b []byte) []byte {
	if clientWords.in(b) == 0 {
		return b
	}
	out := make([]byte, 0, len(b))
	for len(b) > 0 {
		size := commandSize(b)
		line := b[:size]
		found := clientWords.in(line)
		for i, c := range clients {
			if found&(1<<i) != 0 {
				line = c.mask(line)
			}
		}
		out, b = append(out, line...), b[size:]
	}
	return out
}

func commandSize(b []byte) int {
	size := 0
	for {
		end := bytes.IndexByte(b[size:], '\n')
		if end < 0 {
			return len(b)
		}
		size += end + 1
		if !bytes.HasSuffix(bytes.TrimRight(b[:size], "\r\n"), []byte(`\`)) {
			return size
		}
	}
}

func (c client) mask(line []byte) []byte {
	name := c.name.FindIndex(line)
	if name == nil {
		return line
	}
	from := name[1] - 1 // the space after the name is also the one before the option
	out := append([]byte{}, line[:from]...)
	for line = line[from:]; ; {
		at := c.option.FindSubmatchIndex(line)
		if at == nil {
			return append(out, line...)
		}
		group := func(i int) []byte {
			if 2*i >= len(at) || at[2*i] < 0 {
				return nil
			}
			return line[at[2*i]:at[2*i+1]]
		}
		if c.between != nil {
			gap := line[:at[0]]
			if names := c.name.FindAllIndex(line[:at[0]+1], -1); names != nil {
				gap = line[names[len(names)-1][1]-1 : at[0]]
			}
			if !c.between.Match(gap) {
				// The next password comes after the next name.
				next := c.name.FindIndex(line[at[0]+1:])
				if next == nil {
					return append(out, line...)
				}
				skip := at[0] + next[1]
				out, line = append(out, line[:skip]...), line[skip:]
				continue
			}
		}
		opening := group(2)
		if opening == nil {
			opening = openingQuote.Find(line[at[0]:at[1]])
		}
		if opening == nil {
			opening = group(1)
		}
		start := at[1]
		value := line[start : start+valueSize(line[start:], opening, optionEnd+"\n")]
		user := append(append([]byte{}, group(3)...), group(4)...)
		out = append(out, line[:start]...)
		if len(value) > 0 && !marker.Match(value) && string(value) != `\` && !afterText.Match(value) && !c.other.Match(append(user, value...)) {
			out = append(out, Masked...)
			start += len(value)
		}
		line = line[start:]
	}
}

// itemMask masks the items of a command, one by one, as each of them alone does not tell the
// program.
type itemMask struct {
	of   *client
	next bool   // the value is the next item
	last string // the item before
}

func (m *itemMask) mask(item string) string {
	if name := programPath.FindStringSubmatch(item); name != nil {
		for i := range clients {
			if clients[i].name.MatchString(name[1]+" ") && !m.next {
				m.of, m.last = &clients[i], ""
				return item
			}
		}
	}
	if m.of != nil && m.of.runs && !m.next && m.last != "-P" && !strings.HasPrefix(item, "-") {
		m.of = nil
	}
	m.last = item
	if m.of == nil {
		return item
	}
	re := m.of.item
	if m.next {
		re = m.of.user
	}
	m.next = !m.next && m.of.nameOnly != nil && m.of.nameOnly.MatchString(item)
	if re == nil {
		return item
	}
	at := re.FindStringSubmatchIndex(item)
	if at == nil || m.of.other.MatchString(item[at[2]:]) {
		return item
	}
	return item[:at[2]] + Masked
}
