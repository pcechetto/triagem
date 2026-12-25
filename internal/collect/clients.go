package collect

import (
	"bytes"
	"regexp"
)

// client is a program with an option for the password that does not have its name, so only the
// program tells what the option is: curl -u user:password and mysql -p<password>. In other
// programs, -u is a user and -p is a port or a folder.
type client struct {
	name *regexp.Regexp
	// option ends where the password starts. Its groups are the quote before the option, the
	// one that opens the value, and the user, with its colon.
	option *regexp.Regexp
	// item is the option with its value as one item of a command, and nameOnly without it.
	item, nameOnly *regexp.Regexp
	// user is the value when it comes in the next item.
	user *regexp.Regexp
	// other tells the values of the same option in another program of the same line.
	other *regexp.Regexp
}

const (
	curlShort = `-[#0-9BGIJLMNORSZafgijklnpqsv]*[uU]`
	curlLong  = `--(?:proxy-)?user`
	curlUser  = `(?:(` + quote + `)([^:"'\n]*:)|([^\s:"']*:))`
	mysqlName = `(?:mysql|mariadb)(?:dump|admin|check|import|show|slap|sh|pump|binlog|[_-]upgrade|-(?:dump|admin|check|import|show|slap|binlog))?`
)

var (
	clientWords = [][]byte{[]byte("curl"), []byte("mysql"), []byte("mariadb")}
	clients     = []client{
		{
			name:     regexp.MustCompile(`\bcurl(?:\.exe)?[\s"'\\]`),
			option:   regexp.MustCompile(`(?:\s|(` + quote + `))(?:(?:` + curlShort + `[ \t]*|` + curlLong + `[ \t=]+)|(?:` + curlShort + `|` + curlLong + `)` + quote + `[ \t]*,?[ \t]*)` + curlUser),
			item:     regexp.MustCompile(`^(?:` + curlShort + `[ \t]*|` + curlLong + `=)[^:]*:(.+)$`),
			nameOnly: regexp.MustCompile(`^(?:` + curlShort + `|` + curlLong + `)$`),
			user:     regexp.MustCompile(`^[^:]*:(.+)$`),
			// The user and the group of docker run -u 1000:1000.
			other: regexp.MustCompile(`^\d+:\d+$`),
		},
		{
			name:   regexp.MustCompile(`\b` + mysqlName + `(?:\.exe)?[\s"'\\]`),
			option: regexp.MustCompile(`(?:(` + quote + `)-p|\s-p(` + quote + `)?)()()`),
			item:   regexp.MustCompile(`^-p(.+)$`),
			// docker run --name mysql -p3306:3306, mkdir -pv and -path=x.
			other: regexp.MustCompile(`^(?:(?:[\d.]+:)?\d+:\d+(?:/[a-z]+)?|[A-Za-z]{1,2}|(?:ath|ort|refix|rofile)=.*)$`),
		},
	}
	// programPath is the name of a program alone, as the first item of a command.
	programPath = regexp.MustCompile(`^(?:.*[/\\])?([\w.-]+)$`)
	// afterText: the quote before it closed the command, as in "mysql -p" failed.
	afterText = regexp.MustCompile(`^[\s,;:.)\]}]`)
)

// maskClients masks the passwords in the commands of the clients. A command of a script may
// go on in the next line, after a backslash.
func maskClients(b []byte) []byte {
	if !containsAny(b, clientWords) {
		return b
	}
	out := make([]byte, 0, len(b))
	for len(b) > 0 {
		size := commandSize(b)
		line := b[:size]
		if containsAny(line, clientWords) {
			for _, c := range clients {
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
			if at[2*i] < 0 {
				return nil
			}
			return line[at[2*i]:at[2*i+1]]
		}
		opening := group(2)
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
	next bool // the value is the next item
}

func (m *itemMask) mask(item string) string {
	if name := programPath.FindStringSubmatch(item); name != nil {
		for i := range clients {
			if clients[i].name.MatchString(name[1]+" ") && !m.next {
				m.of = &clients[i]
				return item
			}
		}
	}
	if m.of == nil {
		return item
	}
	re := m.of.item
	if m.next {
		re = m.of.user
	}
	m.next = !m.next && m.of.nameOnly != nil && m.of.nameOnly.MatchString(item)
	at := re.FindStringSubmatchIndex(item)
	if at == nil || m.of.other.MatchString(item[at[2]:]) {
		return item
	}
	return item[:at[2]] + Masked
}
