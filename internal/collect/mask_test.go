package collect

import (
	"math/rand/v2"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

// Each format, in a text of a program and in one of Kubernetes. Without message, both
// are the same.
func TestMaskFormats(t *testing.T) {
	for _, c := range []struct{ in, want, message string }{
		// URL
		{`redis://:leak@redis:6379/0 up`, `redis://:[MASKED]@redis:6379/0 up`, ""},
		{`postgres://app:p@leak@db/x up`, `postgres://app:[MASKED]@db/x up`, ""},
		{`redis://:a@leak@h/0 redis://:leak@i/0`, `redis://:[MASKED]@h/0 redis://:[MASKED]@i/0`, ""},
		{`{"url":"redis://:leak@redis","mail":"a@b.c"}`, `{"url":"redis://:[MASKED]@redis","mail":"a@b.c"}`, ""},
		{`http://app:leak@mq?mail=a@b.c`, `http://app:[MASKED]@mq?mail=a@b.c`, ""},
		{`on http://:8080/ and https://r.example:5000/app@sha256:ab`, `on http://:8080/ and https://r.example:5000/app@sha256:ab`, ""},
		// Quotes
		{`password='leak' ok`, `password='[MASKED]' ok`, ""},
		{`{'password': 'leak', 'user': 'u'}`, `{'password': '[MASKED]', 'user': 'u'}`, ""},
		{`{"password" : "leak"}`, `{"password" : "[MASKED]"}`, ""},
		{`password="two leak" ok`, `password="[MASKED]" ok`, ""},
		{`password='two leak' ok`, `password='[MASKED]' ok`, ""},
		{`{"password": "abc\"leak", "user": "u"}`, `{"password": "[MASKED]", "user": "u"}`, ""},
		{`{"password": "leak\\", "user": "u"}`, `{"password": "[MASKED]", "user": "u"}`, ""},
		{`password='it''s leak' ok`, `password='[MASKED]' ok`, ""},
		{`password:"leak"`, `password:"[MASKED]"`, ""},
		{`{:password=>"leak"}`, `{:password=>"[MASKED]"}`, ""},
		{`password := "leak"`, `password := "[MASKED]"`, ""},
		{`password == 'leak'`, `password == '[MASKED]'`, ""},
		{`password="leak cut`, `password="[MASKED]`, ""},
		{"password='leak cut\nnext line'", "password='[MASKED]\nnext line'", ""},
		// Text in quotes inside another
		{`{"m":"{\"password\":\"leak\",\"user\":\"u\"}"}`, `{"m":"{\"password\":\"[MASKED]\",\"user\":\"u\"}"}`, ""},
		{`{"m":"{\"password\": \"a\\\"leak\", \"user\":\"u\"}"}`, `{"m":"{\"password\": \"[MASKED]\", \"user\":\"u\"}"}`, ""},
		{`{"m":"{\"password\": \"leak\\\\\", \"user\":\"u\"}"}`, `{"m":"{\"password\": \"[MASKED]\", \"user\":\"u\"}"}`, ""},
		{`"{\"m\":\"{\\\"password\\\":\\\"two leak\\\"}\"}"`, `"{\"m\":\"{\\\"password\\\":\\\"[MASKED]\\\"}\"}"`, ""},
		{`{"m":"token=leak\",x"}`, `{"m":"token=[MASKED]\",x"}`, ""},
		// Options
		{`mysql --password leak -u app`, `mysql --password [MASKED] -u app`, ""},
		{`app -token leak`, `app -token [MASKED]`, ""},
		{`command "mysql --password leak" timed out`, `command "mysql --password [MASKED]" timed out`, ""},
		{`--password 'two leak' --user u`, `--password '[MASKED]' --user u`, ""},
		{`--api-key "two leak"; date`, `--api-key "[MASKED]"; date`, ""},
		{`$(get --token leak)|sort`, `$(get --token [MASKED])|sort`, ""},
		{`Command '['mysql', '--password', 'leak']' returned 1`, `Command '['mysql', '--password', '[MASKED]']' returned 1`, ""},
		{`["mysql" "--password" "leak"]`, `["mysql" "--password" "[MASKED]"]`, ""},
		{`a,--token leak;--secret leak`, `a,--token [MASKED];--secret [MASKED]`, ""},
		{`--token leak,password='leak'`, `--token [MASKED]'[MASKED]'`, ""},
		{`--token leak,password='-leak'`, `--token [MASKED]'[MASKED]'`, ""},
		{`bad token: --secret leak`, `bad token: [MASKED] [MASKED]`, `bad token: --secret [MASKED]`},
		{`--token leak --secret leak`, `--token [MASKED] --secret [MASKED]`, ""},
		// The value of --password-file is a path, but --password-file=/x was always masked.
		{`--password-file /etc/leak`, `--password-file [MASKED]`, ""},
		// Names
		{`passwd=leak senha=leak access_key=leak accessKey=leak`, `passwd=[MASKED] senha=[MASKED] access_key=[MASKED] accessKey=[MASKED]`, ""},
		{`private_key=leak API-KEY=leak client_secret=leak`, `private_key=[MASKED] API-KEY=[MASKED] client_secret=[MASKED]`, ""},
		{`pass=leak DB_PASS=leak dbPass=leak smtp.pass=leak`, `pass=[MASKED] DB_PASS=[MASKED] dbPass=[MASKED] smtp.pass=[MASKED]`, ""},
		{`Server=db;Uid=sa;Pwd=leak;`, `Server=db;Uid=sa;Pwd=[MASKED];`, ""},
		{`credential=leak aws_credentials='leak' dbCredential="leak"`, `credential=[MASKED] aws_credentials='[MASKED]' dbCredential="[MASKED]"`, ""},
		{`{"pass":"leak","pwd":"leak","credential":"leak"}`, `{"pass":"[MASKED]","pwd":"[MASKED]","credential":"[MASKED]"}`, ""},
		{`user: u pass: leak pwd: leak`, `user: u pass: [MASKED] pwd: [MASKED]`, `user: u pass: leak pwd: leak`},
		{`app --pass leak --db-pwd leak --credential leak --pass=leak`, `app --pass [MASKED] --db-pwd [MASKED] --credential [MASKED] --pass=[MASKED]`, ""},
		{`openssl -passin pass:leak -pass pass:leak`, `openssl -passin pass:[MASKED] -pass [MASKED]`, ""},
		{`pass=1234 pwd=123 DB_PWD=/leak`, `pass=[MASKED] pwd=[MASKED] DB_PWD=[MASKED]`, ""},
		{`DBPASS=leak SSHPASS='leak' userpass=leak DBPWD=/leak`, `DBPASS=[MASKED] SSHPASS='[MASKED]' userpass=[MASKED] DBPWD=[MASKED]`, ""},
		{`mqtt.subPass=leak {"dbAllPass":"leak"} --subPass leak`, `mqtt.subPass=[MASKED] {"dbAllPass":"[MASKED]"} --subPass [MASKED]`, ""},
		{`{"name":"SSHPASS","value":"leak"} app --dbpass leak`, `{"name":"SSHPASS","value":"[MASKED]"} app --dbpass [MASKED]`, ""},
		// Lists
		{`{"password":["leak"],"user":["u"]}`, `{"password":["[MASKED]"],"user":["u"]}`, ""},
		{`{"X-Api-Key": [ "leak", "two leak" ,"","leak"], "code": ["5"]}`, `{"X-Api-Key": [ "[MASKED]", "[MASKED]" ,"","[MASKED]"], "code": ["5"]}`, ""},
		{`{"m":"{\"token\":[\"leak\",\"leak\"],\"user\":[\"u\"]}"}`, `{"m":"{\"token\":[\"[MASKED]\",\"[MASKED]\"],\"user\":[\"u\"]}"}`, ""},
		{`tokens=["leak" "leak"] user=["u" "v"]`, `tokens=["[MASKED]" "[MASKED]"] user=["u" "v"]`, ""},
		{`tokens: ['leak', 'leak'] ok`, `tokens: ['[MASKED]', '[MASKED]'] ok`, `tokens: ['leak', 'leak'] ok`},
		{`{"token":["eyJhbGciOi.eyJzdWIiOi.abcdefghi","leak"]}`, `{"token":["[MASKED: jwt]","[MASKED]"]}`, ""},
		{`bad token: password=["leak" "leak"]`, `bad token: [MASKED]"[MASKED]" "[MASKED]"]`, `bad token: password=["[MASKED]" "[MASKED]"]`},
		{`{"token":["leak api_key=","leak"]}`, `{"token":["[MASKED]","[MASKED]"]}`, ""},
		{`password:["leak","leak"]`, `password:["[MASKED]","[MASKED]"]`, ""},
		{`msg="bad tokens=[" x password="leak"`, `msg="bad tokens=["[MASKED]"[MASKED]"`, ""},
		{`msg="no tokens=[" password="leak"`, `msg="no tokens=[" password="[MASKED]"`, ""},
		// Headers
		{`> Authorization: Token leak12345`, `> Authorization: Token [MASKED]`, ""},
		{`-H 'authorization: token leakleakleakleak' -v`, `-H 'authorization: token [MASKED]' -v`, ""},
		{`{"Authorization":["ApiKey leak1=="],"a":1}`, `{"Authorization":["ApiKey [MASKED]"],"a":1}`, ""},
		{`map[Authorization:[Splunk leak-1-a] Host:[h]]`, `map[Authorization:[Splunk [MASKED]] Host:[h]]`, ""},
		{`Proxy-Authorization: Negotiate leak1`, `Proxy-Authorization: Negotiate [MASKED]`, ""},
		{`authorization: token oauth2_token=leak`, `authorization: token [MASKED][MASKED]`, ""},
		{`Authorization: Token access_token_secret="leak"`, `Authorization: Token [MASKED]"[MASKED]"`, ""},
		{`bad token: Authorization: Token leak12345`, `bad token: [MASKED] Token [MASKED]`, `bad token: Authorization: Token [MASKED]`},
		{`> Cookie: sid=leak; theme=leak;x=leak`, `> Cookie: [MASKED]`, ""},
		{`< Set-Cookie: sid=leak; Path=/; HttpOnly`, `< Set-Cookie: [MASKED]`, ""},
		{`{"cookie":"sid=leak; b=leak","user":"u"}`, `{"cookie":"[MASKED]","user":"u"}`, ""},
		{`{"m":"{\"Cookie\":\"sid=leak; b=leak\",\"user\":\"u\"}"}`, `{"m":"{\"Cookie\":\"[MASKED]\",\"user\":\"u\"}"}`, ""},
		{`{"Set-Cookie":["sid=leak; Path=/","b=leak"],"code":["5"]}`, `{"Set-Cookie":["[MASKED]"],"code":["5"]}`, ""},
		{`map[Set-Cookie:[sid=leak; Path=/ b=leak] Host:[h]]`, `map[Set-Cookie:[[MASKED]] Host:[h]]`, ""},
		{`curl -b x -H "Cookie: sid=leak" http://a/b?c=d`, `curl -b x -H "Cookie: [MASKED]" http://a/b?c=d`, ""},
		{`{"Cookie":"prefs=a\u0026leak; sid=leak","user":"u"}`, `{"Cookie":"[MASKED]","user":"u"}`, ""},
		{`Cookie: session="leak"; id="leak"; sid=leak`, `Cookie: [MASKED]`, ""},
		{`map[Cookie:[a="leak"; b=leak] Set-Cookie:[a=leak b="leak"] Host:[h]]`, `map[Cookie:[[MASKED]] Set-Cookie:[[MASKED]] Host:[h]]`, ""},
		{`{"cookies":[ "sid=leak", "b=leak" ],"status":500}`, `{"cookies":[ "[MASKED]" ],"status":500}`, ""},
		{`{"m":"{\"cookies\":[\"sid=leak\"],\"status\":500}"}`, `{"m":"{\"cookies\":[\"[MASKED]\"],\"status\":500}"}`, ""},
		{`DB_PASS=command`, `DB_PASS=[MASKED]`, ""}, {`dbPass=exec(leak`, `dbPass=[MASKED]`, ""}, {`sshpass: leak`, `sshpass: [MASKED]`, `sshpass: leak`},
		{`{"cookies":["a=leak",["c=d"]],"status":500}`, `{"cookies":["[MASKED]",["c=d"]],"status":500}`, ""},
		{`{"m":"cookies=[a=leak","user":["x"]}`, `{"m":"cookies=[[MASKED]","user":["x"]}`, ""},
		{`{"m":"cookies=[a=leak","user":"x]"}`, `{"m":"cookies=[[MASKED]","user":"x]"}`, ""},
		{`Cookie:[sid=leak status=500 password=leak`, `Cookie:[[MASKED] status=500 password=[MASKED]`, ""},
		{`cookie= password="leak" x`, `cookie= [MASKED] x`, ""},
		{`Cookie: a=leak; token=eyJhbGciOi.eyJzdWIiOi.abcdefghi; b=leak`, `Cookie: [MASKED]`, ""},
		{`map[Cookie:[a=leak; token=eyJhbGciOi.eyJzdWIiOi.abcdefghi b=leak] Host:[h]]`, `map[Cookie:[[MASKED]] Host:[h]]`, ""},
		// Token as the user of a URL
		{`clone https://leakleakleakleak` + `@git.example/a/b.git`, `clone https://[MASKED]@git.example/a/b.git`, ""},
		{`git+https://leakleakleakleak` + `:@git.example/a https://leakleakleakleak` + `:x-oauth-basic@h/b`, `git+https://[MASKED]:@git.example/a https://[MASKED]:[MASKED]@h/b`, ""},
		// Environment variables
		{`{"name":"DB_PASSWORD","value":"leak"}`, `{"name":"DB_PASSWORD","value":"[MASKED]"}`, ""},
		{`{"name": "DB_PASS", "value": "two leak"}, {"name":"LOG","value":"debug"}`, `{"name": "DB_PASS", "value": "[MASKED]"}, {"name":"LOG","value":"debug"}`, ""},
		{`{"m":"{\"name\":\"DB_PASSWORD\",\"value\":\"leak\"}"}`, `{"m":"{\"name\":\"DB_PASSWORD\",\"value\":\"[MASKED]\"}"}`, ""},
		{`{'key': 'token', 'value': 'leak'}`, `{'key': 'token', 'value': '[MASKED]'}`, ""},
		{`{Name:DB_PASSWORD Value:leak ValueFrom:nil}`, `{Name:DB_PASSWORD Value:[MASKED] ValueFrom:nil}`, ""},
		{`EnvVar{Name:DB_PASSWORD,Value:leak,ValueFrom:nil,}`, `EnvVar{Name:DB_PASSWORD,Value:[MASKED],ValueFrom:nil,}`, ""},
		{`Authorization: Basic leak1234`, `Authorization: Basic [MASKED]`, ""},
		{"id ASIA" + "ABCDEFGHIJKLMNOP", `id [MASKED: aws key]`, ""},
		// A quote that closed a text, and a marker with more after it
		{`level=error msg="invalid password:" token=leak`, `level=error msg="invalid password:" token=[MASKED]`, ""},
		{`msg="bad token:" user=x password="leak"`, `msg="bad token:" user=x password="[MASKED]"`, ""},
		{`{"msg":"bad token:","password":"leak"}`, `{"msg":"bad token:","password":"[MASKED]"}`, ""},
		{`msg="no token=",user=x,password="leak"`, `msg="no token=",user=x,password="[MASKED]"`, ""},
		{`msg="no token=" } password="leak"`, `msg="no token=" } password="[MASKED]"`, ""},
		{`msg="no token=" for x password="leak"`, `msg="no token="[MASKED]"[MASKED]"`, ""},
		// A name after a name: both may be the credential
		{`bad token: password="leak"`, `bad token: [MASKED]"[MASKED]"`, `bad token: password="[MASKED]"`},
		{`bad token= "password": "leak"`, `bad token= "[MASKED]": "[MASKED]"`, ""},
		{`password=secret: denied`, `password=[MASKED] [MASKED]`, `password=[MASKED] denied`},
		{`token_info="eyJhbGciOi.eyJzdWIiOi.abcdefghi user=x password=leak"`, `token_info="[MASKED]"`, ""},
		{`secret="AKIA` + `ABCDEFGHIJKLMNOP leak" ok`, `secret="[MASKED]" ok`, ""},
		{`secret=AKIA` + `ABCDEFGHIJKLMNOP:leak ok`, `secret=[MASKED] ok`, ""},
		{`password="leak` + `==" ok`, `password="[MASKED]" ok`, ""},
		// XML
		{`<password>leak</password><user>u</user>`, `<password>[MASKED]</password><user>u</user>`, ""},
		{`<db.password>two leak</db.password>`, `<db.password>[MASKED]</db.password>`, ""},
		{`<wsse:Password Type="x#PasswordText">leak</wsse:Password>`, `<wsse:Password Type="x#PasswordText">[MASKED]</wsse:Password>`, ""},
		{`<senha><![CDATA[a<leak]]></senha>`, `<senha>[MASKED]</senha>`, ""},
		{`<tokens><token>leak</token><token>leak</token></tokens>`, `<tokens><token>[MASKED]</token><token>[MASKED]</token></tokens>`, ""},
		{`&lt;password&gt;leak&lt;/password&gt;`, `&lt;password&gt;[MASKED]&lt;/password&gt;`, ""},
		{`{"m":"\u003cpassword\u003eleak\u003c/password\u003e"}`, `{"m":"\u003cpassword\u003e[MASKED]\u003c/password\u003e"}`, ""},
		{`<token>eyJhbGciOi.eyJzdWIiOi.abcdefghi</token>`, `<token>[MASKED: jwt]</token>`, ""},
		{`<password>password=leak x</password>`, `<password>[MASKED]</password>`, ""},
		{`<password>leak</pass`, `<password>[MASKED]</pass`, ""},
		{`<property name="password" value="leak"/>`, `<property name="password" value="[MASKED]"/>`, ""},
		// Oracle
		{`jdbc:oracle:thin:app/` + `leak@//db:1521/X up`, `jdbc:oracle:thin:app/[MASKED]@//db:1521/X up`, ""},
		{`url=jdbc:oracle:oci8:app/` + `p@leak@db:1521:X`, `url=jdbc:oracle:oci8:app/[MASKED]@db:1521:X`, ""},
		{`"jdbc:oracle:thin:app/` + `a/leak@(DESCRIPTION=(HOST=h))"`, `"jdbc:oracle:thin:app/[MASKED]@(DESCRIPTION=(HOST=h))"`, ""},
		{`jdbc:oracle:thin:app/\"` + `a leak\"@db:1521/X`, `jdbc:oracle:thin:app/[MASKED]@db:1521/X`, ""},
		// Azure
		{`AccountName=app;AccountKey=leak` + `==;EndpointSuffix=x`, `AccountName=app;AccountKey=[MASKED];EndpointSuffix=x`, ""},
		// Sentences: only a value that looks like a password
		{`login failed for app with password leak1234`, `login failed for app with password [MASKED]`, ""},
		{`Senha do usuario app = leak1234, host h`, `Senha do usuario app = [MASKED], host h`, ""},
		{`password for user app: leak1234`, `password for user app: [MASKED]`, ""},
		{`the password is "leak1234".`, `the password is "[MASKED]".`, ""},
		{`senha é leak1234. PASSWORD 1leak!234`, `senha é [MASKED]. PASSWORD [MASKED]`, ""},
		{`password password leak1234 db_pass = leak5678`, `password password [MASKED] db_pass = [MASKED]`, ""},
		{`with password leak1234` + `==`, `with password [MASKED]`, ""},
		{`with pAssWord leak1234`, `with pAssWord [MASKED]`, ""},
		{`com SeNha leak1234`, `com SeNha [MASKED]`, ""},
		{`with password leak1234&x`, `with password [MASKED]&x`, ""},
		// Tokens known by their prefix, in pieces so that no scanner takes them for real ones
		{"fatal: ghp" + "_abcdefghijklmnopqrstuvwxyz0123456789 denied", `fatal: [MASKED: github token] denied`, ""},
		{"github" + "_pat_11ABCDEFG0abcdefghij_klmnopqrstuvwxyz.", `[MASKED: github token].`, ""},
		{"ghs" + "_12345_eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOi.abcdefghi, x", `[MASKED: github token], x`, ""},
		{"glpat" + "-abcdefghij0123456789 x", `[MASKED: gitlab token] x`, ""},
		{"glrt" + "-abcdefghij0123456789abcdefg.01.0a1b2c3d4", `[MASKED: gitlab token]`, ""},
		{"xoxb" + "-123456789012-abcdefABCDEF x", `[MASKED: slack token] x`, ""},
		{"xapp" + "-1-A0123456789-123456-abcdef", `[MASKED: slack token]`, ""},
		{"/maps?key=AIza" + "SyA-abcdefghijklmnopqrstuvwxyz01234&q=x", `/maps?key=[MASKED: google key]&q=x`, ""},
		{"ya29" + ".a0AfH6SMabcdefghijklmnop x", `[MASKED: google key] x`, ""},
		{"token=ghp" + "_abcdefghijklmnopqrstuvwxyz0123456789", `token=[MASKED: github token]`, ""},
		{"Authorization: token ghp" + "_abcdefghijklmnopqrstuvwxyz0123456789", `Authorization: token [MASKED: github token]`, ""},
		{"Cookie: a=ghp" + "_abcdefghijklmnopqrstuvwxyz0123456789; b=leak", `Cookie: [MASKED]`, ""},
		{"npm" + "_abcdefghijklmnopqrstuvwxyz0123456789 x", `[MASKED] x`, ""},
		{"login hf" + "_abcdefghijklmnopqrstuvwxyzABCDEFGH, x", `login [MASKED], x`, ""},
		{"charge sk" + "_live_abcdefghijklmnop01234567 rk" + "_live_abcdefghijklmnop01234567", `charge [MASKED] [MASKED]`, ""},
		{"NPM_TOKEN=npm" + "_abcdefghijklmnopqrstuvwxyz0123456789", `NPM_TOKEN=[MASKED]`, ""},
		// Slack webhooks and the signature of an Azure SAS
		{"POST https://hooks.slack" + ".com/services/T0LEAK/B0LEAK/leak1234: 404", `POST https://hooks.slack.com/services/[MASKED]: 404`, ""},
		{`{"url":"https:\/\/hooks.slack` + `.com\/services\/T0LEAK\/B0LEAK\/leak1234","m":"\"https://hooks.slack` + `.com/services/T0/B0/leak\""}`,
			`{"url":"https:\/\/hooks.slack.com\/services\/[MASKED]","m":"\"https://hooks.slack.com/services/[MASKED]\""}`, ""},
		{`PUT https://x.blob.example/c?sv=2024&sig=leak%2Bleakleakleakleak%3D&se=2026-12-26T10%3A00Z 403`, `PUT https://x.blob.example/c?sv=2024&sig=[MASKED]&se=2026-12-26T10%3A00Z 403`, ""},
		{`{"u":"https://x.example/c?sv=1\u0026sig=leakleakleakleakleak\u0026se=2"} sv=1&amp;sig=leakleakleakleakleak=&amp;se=2`, `{"u":"https://x.example/c?sv=1\u0026sig=[MASKED]\u0026se=2"} sv=1&amp;sig=[MASKED]&amp;se=2`, ""},
		{`SharedAccessSignature sr=x&sig=leakleakleakleakleak&se=1 SharedAccessSignature sig=leakleakleakleakleak&se=1`, `SharedAccessSignature sr=x&sig=[MASKED]&se=1 SharedAccessSignature sig=[MASKED]&se=1`, ""},
		// Encryption keys, and pwd in a sentence
		{`encryption_key=leak ENCRYPTION-KEY=leak {"encryptionKey":"two leak"} --encryption-key leak`, `encryption_key=[MASKED] ENCRYPTION-KEY=[MASKED] {"encryptionKey":"[MASKED]"} --encryption-key [MASKED]`, ""},
		{`login failed, pwd leak1234. PWD is "leak1234", db_pwd leak1234`, `login failed, pwd [MASKED]. PWD is "[MASKED]", db_pwd [MASKED]`, ""},
		// redis-cli -a, ldapsearch -w and sshpass -p
		{`+ redis-cli -h r -p 6379 -a leak ping`, `+ redis-cli -h r -p 6379 -a [MASKED] ping`, ""},
		{`redis-cli -a 'two leak' ping; redis-cli -a leak ping | grep -a PONG`, `redis-cli -a '[MASKED]' ping; redis-cli -a [MASKED] ping | grep -a PONG`, ""},
		{`redis-cli ping && ls -a /data; /usr/bin/redis-cli -u 'redis://h?a;b' -a leak`, `redis-cli ping && ls -a /data; /usr/bin/redis-cli -u 'redis://h?a;b' -a [MASKED]`, ""},
		{`["redis-cli","-h","a;b","-a","two leak","ping"] ["redis-cli" "-a" "leak"]`, `["redis-cli","-h","a;b","-a","[MASKED]","ping"] ["redis-cli" "-a" "[MASKED]"]`, ""},
		{`{"cmd":"redis-cli -a \"two leak\" ping"} exec "redis-cli -a leak" failed`, `{"cmd":"redis-cli -a \"[MASKED]\" ping"} exec "redis-cli -a [MASKED]" failed`, ""},
		{"redis-cli \\\n  -a leak \\\n  ping\nls -a /data", "redis-cli \\\n  -a [MASKED] \\\n  ping\nls -a /data", ""},
		{`ldapsearch -x -D cn=admin -w leak -b dc=x | grep -w uid`, `ldapsearch -x -D cn=admin -w [MASKED] -b dc=x | grep -w uid`, ""},
		{`ldapmodify -wleak -f x; ldapwhoami -w "two leak"`, `ldapmodify -w[MASKED] -f x; ldapwhoami -w "[MASKED]"`, ""},
		{`["ldapadd","-w","leak"] Command '['ldapdelete', '-wleak']'`, `["ldapadd","-w","[MASKED]"] Command '['ldapdelete', '-w[MASKED]']'`, ""},
		{`sshpass -p leak ssh -p 22 u@h; sshpass -pleak scp -p x u@h:`, `sshpass -p [MASKED] ssh -p 22 u@h; sshpass -p[MASKED] scp -p x u@h:`, ""},
		{`sshpass -v -P "Enter passphrase" -p 'two leak' ssh-add`, `sshpass -v -P "Enter passphrase" -p '[MASKED]' ssh-add`, ""},
		{`["sshpass","-p","leak","ssh","-p","22","h"]`, `["sshpass","-p","[MASKED]","ssh","-p","22","h"]`, ""},
		// curl -u and mysql -p
		{`+ curl -fsS -u admin:leak https://h:8080/x`, `+ curl -fsS -u admin:[MASKED] https://h:8080/x`, ""},
		{`curl -uadmin:leak h; curl -sSu admin:leak h`, `curl -uadmin:[MASKED] h; curl -sSu admin:[MASKED] h`, ""},
		{`/usr/bin/curl --user admin:leak --proxy-user=p:leak h`, `/usr/bin/curl --user admin:[MASKED] --proxy-user=p:[MASKED] h`, ""},
		{`curl -H 'A: b; c' -u 'CORP\ana b:two leak' h`, `curl -H 'A: b; c' -u 'CORP\ana b:[MASKED]' h`, ""},
		{`{"cmd":"curl -u \"admin:leak\" h"}`, `{"cmd":"curl -u \"admin:[MASKED]\" h"}`, ""},
		{`["curl","-u","admin:two leak","h"] ["curl" "-U" "p:leak"]`, `["curl","-u","admin:[MASKED]","h"] ["curl" "-U" "p:[MASKED]"]`, ""},
		{`Command '['curl', '-u', 'admin:leak']'`, `Command '['curl', '-u', 'admin:[MASKED]']'`, ""},
		{`curl -u :leak h`, `curl -u :[MASKED] h`, ""},
		{"curl -f \\\n  -u admin:leak \\\n  h\nnext", "curl -f \\\n  -u admin:[MASKED] \\\n  h\nnext", ""},
		{`mysql -uroot -pleak app`, `mysql -uroot -p[MASKED] app`, ""},
		{`mysqladmin ping -h x -p'two leak' && mysqldump -p"leak" db`, `mysqladmin ping -h x -p'[MASKED]' && mysqldump -p"[MASKED]" db`, ""},
		{`["mysql","-uroot","-ptwo leak","-e","select 1"]`, `["mysql","-uroot","-p[MASKED]","-e","select 1"]`, ""},
		{`exec "mariadb-admin -pleak ping" failed`, `exec "mariadb-admin -p[MASKED] ping" failed`, ""},
		{"mysql \\\n  -pleak \\\n  app", "mysql \\\n  -p[MASKED] \\\n  app", ""},
		// Passphrases and sessions
		{`passphrase=leak PASS_PHRASE=leak --passphrase leak {"keyPassphrase":"two leak"}`, `passphrase=[MASKED] PASS_PHRASE=[MASKED] --passphrase [MASKED] {"keyPassphrase":"[MASKED]"}`, ""},
		{`session_id=leak1234 user=u`, `session_id=[MASKED] user=u`, ""},
		{`GET /x;jsessionid=0A1BLEAK2C3D4E5F.node1?a=b`, `GET /x;jsessionid=[MASKED]?a=b`, ""},
		{`{"sessionId":"leak-0123-4567","PHPSESSID":"leak12345"}`, `{"sessionId":"[MASKED]","PHPSESSID":"[MASKED]"}`, ""},
		{`Cookie: JSESSIONID=leak12345; b=leak`, `Cookie: [MASKED]`, ""},
		// In a sentence of Kubernetes, a colon and a space are punctuation.
		{`password: leak`, `password: [MASKED]`, `password: leak`},
		{`password: 'two leak'`, `password: '[MASKED]'`, `password: 'two leak'`},
	} {
		if c.message == "" {
			c.message = c.want
		}
		for name, got := range map[string]string{"output": maskOutput(c.in), "message": maskMessage(c.in)} {
			want := map[string]string{"output": c.want, "message": c.message}[name]
			if got != want {
				t.Errorf("%s of %s\n got %s\nwant %s", name, c.in, got, want)
			}
		}
		if again := maskOutput(c.want); again != c.want {
			t.Errorf("masked twice: %s\n%s", c.want, again)
		}
	}
}

// What only looks like a credential stays: it is the evidence.
func TestMaskKeeps(t *testing.T) {
	for _, s := range []string{
		`"password": "", 'password': '', password=""`,
		`{"error":"missing password=","code":5}`,
		`{"error":"invalid token: ","user":"bob"}`,
		`{"m":"{\"error\":\"missing token=\",\"code\":5}"}`,
		`msg="invalid token:" err="boom"`,
		`msg="invalid token:" level=error`,
		`{"secret": {"name": "tls"}}`,
		"Enter password:\n2026-12-23T10:00:00Z connected",
		"--token\n2026-12-23T10:00:00Z connected",
		`app --token --verbose`,
		`app --token -v`,
		`['app', '--token', '--verbose']`,
		`app --token | sort`,
		`app --password > /dev/null`,
		`the flag --token is required`,
		`use --password or --token.`,
		`--token has been deprecated`,
		`db-token failed`,
		`pass=5 fail=0`, `pass: 12, fail: 1`, `{"pass":12,"fail":0}`, `pass=5/10 pass=98%`, `checks_pass=true`, `# pass 5`,
		`--- PASS: TestServe (0.00s)`, `PASS: test_login`,
		`bypass=all by_pass=all ByPass=all proxy-by-pass=all compass=north`, `passed=yes passing=yes passenger=ana pass_rate=high`,
		`BYPASS=on COMPASS=north NOPROXY_BYPASS=on encompass=x lowpass=f multipass=x`, `DBPASS=5`, `{"bypass":["a","b"]}`, `Compass=north ByPass=on`,
		`/bin/sh: 1: sshpass: not found`, `sshpass: command not found`, `exec: "sshpass": executable file not found in $PATH`,
		`ssh_askpass: exec(/usr/bin/ssh-askpass): No such file or directory`, `XPASS: tests/test_a.py::test_x`,
		`{"cookies":[{"name":"sid","value":"abc=="}],"status":500}`, `{"cookies":["theme",{"name":"sid","value":"abc=","attrs":["Secure"]}],"status":500}`,
		`["bad cookies: [","/x?a=1"]`, `{"msg":"bad cookies: [","url":"/x?a=1","error":"timeout","tags":["y"]}`, `{"msg":"bad cookies: [","req":{"url":"/x?a=1"},"error":"timeout","tags":["y"]}`,
		`{"pass":["5"]}`, `{"password":[]}`, `{"password":[""]}`, `{"passwords":[{"id":1}]}`,
		`authorization: token expired`, `Authorization: token is not valid`, `authorization: denied by policy v1`, `the token 12345 of Authorization`,
		`cookie: not found`, `invalid cookie name=x`, `Set-Cookie: `, `"cookie":""`, `cookies=[]`, `cookies: 3`,
		`git clone git@git.example:a/b.git`, `ssh://git@git.example/a`, `https://git@git.example/a`, `git+https://my-org@git.example/a`, `postgres://application_reader@db/x`,
		`https://registry.example.com/a/b@sha256:ab`, `https://registry.example.com?mail=a@b.c`,
		`proxy_pass=http://10.0.0.1:8080`, `{"Access-Control-Allow-Credentials":"true"}`,
		`pwd=/app PWD=/srv/app OLDPWD=/x`, `pwd: "/app"`, `pwd=.`, `pwd=C:\app`, `cd $(pwd) && ls`, `pwd=$(pwd)`, `docker run --pwd /app`,
		`GOOGLE_APPLICATION_CREDENTIALS=/var/run/key.json`, `credentials=~/.aws/credentials`,
		`failed to load credentials: open /root/.aws/credentials: no such file or directory`,
		`NoCredentialProviders: no valid providers in chain`, `botocore.exceptions.NoCredentialsError: Unable to locate credentials`,
		`{"name":"DB_PASSWORD","valueFrom":{"secretKeyRef":{"name":"db","key":"pass"}}}`, `{"name":"LOG_LEVEL","value":"debug"}`,
		`a pre--token x`,
		// What looks like a token, or like an option of curl and of mysql
		`gluster-storage-provisioner-0123456789ab`, `ghp_short`, `glpat-x`, `xoxo-1`, `the ghs_ prefix`, `AIza`, `aizawa-service-0123456789`,
		`curl -u admin https://h:8080/x`, `curl -u admin: h`, `curl: (6) Could not resolve host: h`, `curl --user-agent "app: 1" h`, `curl -H "Host: h" http://h:80`,
		`curl h && docker run -u 1000:1000 x`, `sudo -u app:x`, `libcurl -u a:b`, `"curl -u" failed: x`, "curl h\nrun -u a:b",
		`mysql -u root -p`, `mysql -p app`, `mysql -P3306 -h h`, `["mysql","-p","app"]`, `"mysql -p" failed x`, `{"cmd":"mysql -p","code":5}`,
		`docker run --name mysql -p3306:3306 mysql:8`, `mysqldump db > x; mkdir -pv /y`, `mysql_exporter -port=1`, `mysql -path=/x`, `psql -pleak`, `mysqld -p5x`,
		`npm_config_registry=https://r.example npm_package_name=x`, `npm_short hf_hub_download sk_live_x`, `https://hooks.slack.com/services/`,
		`GET /x?sig=1&sigma=abcdefghijklmnopqrstuvwxyz`, `sig=SIGTERM`, `design=abcdefghijklmnopqrstuvwxyz`, `encryption key rotation`, `encryption=aes256`,
		`pwd /srv/app1234`, `pwd is wrong`, `cd $(pwd) app12345`, `cwd app12345`,
		`redis-cli -h r -p 6379 ping`, `"redis-cli -a" failed: x`, `redis-cli -a -h r`, `redis-cli: the flag -a is unsafe`, `redis-cli --no-auth-warning ping`, `redis-server -a x`,
		`Warning: Using a password with '-a' or '-u' option on the command line interface may not be safe.`,
		`ldapsearch -x -W -b dc=x`, `ldapsearch -LLL uid=a | grep -w uid`, `"ldapsearch -w" failed: x`, `ldap: connection -w x`,
		`sshpass -e ssh -p 22 h`, `sshpass -f /x/file ssh -p 22 h`, `["sshpass","-e","ssh","-p","22"]`, `ssh -p 22 h`,
		// Documents and contacts are data of the case, not credentials
		`cliente maria@example.com cpf 111.444.777-35 cnpj 11.222.333/0001-81 rg 12.345.678-9`, `{"cpf":"11144477735","email":"maria@example.com","documento":"AB1234567"}`,
		`chave de acesso 35261211222333000181550010000012341000012345`, `auth=ldap`, `secret app12345 not found`,
		`session_id=42 waits for session_id=1735041600`, `sessionId: null`, `"session_id":""`, `session_id: not found`, `Enter passphrase for key '/x'`,
		// XML and Oracle without a credential
		`<password></password><password/>`, `usage: app --user <user> <password> [flags]`, `<secret><name>tls</name></secret>`, `<pass>5</pass>`,
		`app <password> [flags] </dev/null`, "<password>\nname</password>", "<token\nid=\"1\">name</token>", "password\nabcd12345", "jdbc:oracle:thin:app/\nx@h",
		`<label for="password">Enter it</label>`, `jdbc:oracle:thin:@//db:1521/X`, `jdbc:oracle:thin:/@db`, `jdbc:oracle:thin:@db:1521/X user a@b.c`,
		// Sentences about a password
		`password authentication failed for user "app1234"`,
		`password for user=app12345 is wrong`, `invalid password for user app12345`, `password SCRAM-SHA-256 authentication`, `password encryption sha256`, `password sha256crypt`, `password pbkdf2_sha256 hash`, `password 30minutes left`, `password user=app12345 is wrong`,
		`bad password 2026-12-24T10:00:00Z retry`, `wrong password ORA-01017: invalid username/password; logon denied`, `wrong password SQLSTATE[28000]`,
		`password expires in 30days`, `reset password https://h/reset1`, `password /etc/app1/file`, `password abc123`, `expired password 1735041600`, `senha incorreta para o usuario app12345`,
		// The error of a file whose name looks like the one of a credential.
		`mkdir /etc/passwd: not a directory`,
		`open /var/run/secrets/kubernetes.io/serviceaccount/token: no such file or directory`,
		`cat: /run/secrets/db-password: Permission denied`, `sh: can't open '/run/secrets/token': No such file or directory`,
		`{"error":"open /run/secrets/api_key: is a directory"}`, `rm: secret.txt: Read-only file system`,
		`failed to read token: open /run/secrets/token: permission denied`, `loading secret: stat C:\app\secret: file does not exist`,
		`exec: "/app/get-token": executable file not found in $PATH`, `exec /app/get-token: exec format error`,
		`Post "https://auth.example/oauth/token": dial tcp 192.0.2.1:443: connect: connection refused`,
		`error mounting "/var/lib/kubelet/x" to rootfs at "/etc/passwd": mount src=/var/lib/kubelet/x, dst=/etc/passwd: not a directory`,
	} {
		if got := maskOutput(s); got != s {
			t.Errorf("changed:\n%s\n%s", s, got)
		}
	}
}

// Only the words of the system stay: what comes in their place, or after them, may be a
// credential.
func TestMaskAroundFileErrors(t *testing.T) {
	for in, want := range map[string]string{
		`/etc/passwd: leak`:                      `/etc/passwd: [MASKED]`,
		`/run/secrets/token: leak not found`:     `/run/secrets/token: [MASKED] not found`,
		`password=permission denied`:             `password=[MASKED] denied`,
		`"password": "permission denied"`:        `"password": "[MASKED]"`,
		`--token permission denied`:              `--token [MASKED] denied`,
		`token: permission`:                      `token: [MASKED]`,
		`token: open`:                            `token: [MASKED]`,
		`token: open sesame`:                     `token: [MASKED] sesame`,
		`password: permission denied1`:           `password: [MASKED] denied1`,
		`token: no such file or directory2`:      `token: [MASKED] such file or directory2`,
		`/x/token: permission denied token=leak`: `/x/token: permission denied token=[MASKED]`,
		`token: open /x/token: leak`:             `token: open /x/token: [MASKED]`,
		`{"token":["permission denied","leak"]}`: `{"token":["[MASKED]","[MASKED]"]}`,
		`{"token":["leak","permission denied"]}`: `{"token":["[MASKED]","[MASKED]"]}`,
	} {
		if got := maskOutput(in); got != want {
			t.Errorf("%s\n got %s\nwant %s", in, got, want)
		}
	}
}

// The command of a probe is one text in evidence.json: a value with a space is one item,
// and a header may be in two.
func TestMaskProbeCommand(t *testing.T) {
	command := []string{"get", "--token", "two leak", "-H", "Authorization: Bearer", "leak12345"}
	got := probeAction(corev1.ProbeHandler{Exec: &corev1.ExecAction{Command: command}})
	if want := "exec get --token [MASKED] -H Authorization: Bearer [MASKED]"; got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
	if command[2] != "two leak" {
		t.Error("the object read from the API must not change")
	}
}

func TestMaskCommand(t *testing.T) {
	for _, c := range []struct{ command, args, wantCommand, wantArgs string }{
		{"mysql|--password|leak|-u|app", "", "mysql|--password|[MASKED]|-u|app", ""},
		{"mysql|--password", "two leak, and more|x", "mysql|--password", "[MASKED]|x"},
		{"app|--token|--verbose|on", "", "app|--token|--verbose|on", ""},
		{"app|--token||on", "", "app|--token||on", ""},
		{"app|--token|leak|--secret|leak|on", "", "app|--token|[MASKED]|--secret|[MASKED]|on", ""},
		{"app|--token=leak|on", "", "app|--token=[MASKED]|on", ""},
		{"app|--password-file|/etc/leak", "", "app|--password-file|[MASKED]", ""},
		{"sh|-c|app --token leak", "token|on", "sh|-c|app --token [MASKED]", "token|on"},
		{"", "--token", "", "--token"},
		{"app|--pass|leak|--pwd|leak|--credential|leak", "", "app|--pass|[MASKED]|--pwd|[MASKED]|--credential|[MASKED]", ""},
		{"curl|-s|-u|admin:two leak|h", "", "curl|-s|-u|admin:[MASKED]|h", ""},
		{"/usr/bin/curl", "-uadmin:leak|--proxy-user=p:leak|--user|admin:leak|h:80", "/usr/bin/curl", "-uadmin:[MASKED]|--proxy-user=p:[MASKED]|--user|admin:[MASKED]|h:80"},
		{"curl|-u|admin|http://h:80", "", "curl|-u|admin|http://h:80", ""},
		{"mysqladmin|ping|-uroot|-ptwo leak", "", "mysqladmin|ping|-uroot|-p[MASKED]", ""},
		{"mysql|-p|app", "", "mysql|-p|app", ""},
		{"redis-cli|-h|a;b|-a|two leak|ping", "", "redis-cli|-h|a;b|-a|[MASKED]|ping", ""},
		{"/usr/bin/redis-cli|-a", "leak|ping", "/usr/bin/redis-cli|-a", "[MASKED]|ping"},
		{"redis-cli|-a|-h|r", "", "redis-cli|-a|-h|r", ""},
		{"ldapsearch|-x|-w|leak|-wleak|-W", "", "ldapsearch|-x|-w|[MASKED]|-w[MASKED]|-W", ""},
		{"sshpass|-p|leak|ssh|-p|22|h", "", "sshpass|-p|[MASKED]|ssh|-p|22|h", ""},
		{"sshpass|-v|-P|passphrase|-pleak|scp|-p|x", "", "sshpass|-v|-P|passphrase|-p[MASKED]|scp|-p|x", ""},
		{"sshpass|-e|ssh|-p|22|h", "", "sshpass|-e|ssh|-p|22|h", ""},
		{"sh|-c|redis-cli -a leak ping", "", "sh|-c|redis-cli -a [MASKED] ping", ""},
		{"psql|-p5432|-u|a:b", "", "psql|-p5432|-u|a:b", ""},
		{"app|--pwd|/app|--credentials|/etc/key.json|--min-pass|5", "", "app|--pwd|/app|--credentials|/etc/key.json|--min-pass|5", ""},
	} {
		command, args := strings.Split(c.command, "|"), strings.Split(c.args, "|")
		maskCommand(command, args)
		if a, b := strings.Join(command, "|"), strings.Join(args, "|"); a != c.wantCommand || b != c.wantArgs {
			t.Errorf("%s + %s\n got %s + %s\nwant %s + %s", c.command, c.args, a, b, c.wantCommand, c.wantArgs)
		}
	}
}

// Lines made of pieces of real logs, in any order: a quote that closes a text may look like
// one that opens a value, and a name may come after another name. The order is always the
// same, as the seed is fixed.
func TestMaskMixedLines(t *testing.T) {
	names := []string{"password", "db_password", "token", "api_key", "DB_SECRET", "db_pass", "dbPwd"}
	pieces := []string{
		`N=S`, `N: S`, `N="S"`, `N='S'`, `N="S S"`, `"N":"S"`, `"N": "S"`, `'N': 'S'`, `\"N\":\"S\"`, `N = S`, `--N=S`, `--N S`, `--N "S"`, `redis://u:S@h:1`, `redis://:S@h`, `Bearer S`, `/x?N=S`, `{"name":"N","value":"S"}`,
		`<N>S</N>`, `<N a="b">S S</N>`, `&lt;N&gt;S&lt;/N&gt;`, `jdbc:oracle:thin:u/S@h:1`, `with password S`, `AccountKey=S`,
		`msg="bad N:"`, `msg="no N="`, `msg="N is wrong"`, `"error":"no N="`, `"msg":"Enter N:"`, `level=error`, `err="conn refused"`, `"code":5`, `it's`, `{`, `}`, `[`, `]`,
		`N:`, `N=`, `N=""`, `N=''`, `'`, `"`, `(x)`, `eyJhbGciOi.eyJzdWIiOi.abcdefghi`, `N="eyJhbGciOi.eyJzdWIiOi.abcdefghi"`,
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 30000 {
		line := ""
		for range 1 + r.IntN(4) {
			piece := strings.ReplaceAll(pieces[r.IntN(len(pieces))], "N", names[r.IntN(len(names))])
			piece = strings.ReplaceAll(strings.ReplaceAll(piece, "DB_SECRET", "db_secret"), "S", "leak12345")
			line += piece + []string{" ", ",", ", ", ";", "&"}[r.IntN(5)]
		}
		if got := maskOutput(line); strings.Contains(got, "leak") {
			t.Fatalf("%s\n%s", line, got)
		}
	}
}

// An annotation has its whole value redacted, so pass and pwd count only as a word.
func TestSensitiveAnnotationKey(t *testing.T) {
	for _, k := range []string{"pass", "x.io/pass", "x.io/db-pass", "db_pwd", "dbPass", "x.io/smtpPwd", "x.io/api-key", "x.io/passphrase", "credentials"} {
		if !sensitiveAnnotationKey.MatchString(k) {
			t.Errorf("%s should be redacted", k)
		}
	}
	for _, k := range []string{"x.io/bypass", "x.io/compass", "x.io/pass-rate", "x.io/passed", "x.io/oldpwd"} {
		if sensitiveAnnotationKey.MatchString(k) {
			t.Errorf("%s should stay", k)
		}
	}
}
