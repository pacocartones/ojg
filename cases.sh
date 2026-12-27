R=$PWD; T=$(mktemp -d)
go build -o $T/oj ./cmd/oj || exit 1
# overlay: another way to fix it, the default file first and the -f file on top
cp -r $R $T/src
python3 - $T/src/cmd/oj/main.go <<'PY'
import sys, re
p = sys.argv[1]; s = open(p).read()
i = s.index("func loadConfig() {"); j = s.index("func applyConf(")
s = s[:i] + '''func loadConfig() {
	if confFile == "-" {
		return
	}
	home := os.Getenv("HOME")
	for _, path := range []string{"./.oj-config.sen", "./.oj-config.json", home + "/.oj-config.sen", home + "/.oj-config.json"} {
		f, err := os.Open(path)
		if err == nil {
			if conf, err := sen.ParseReader(f); err == nil {
				applyConf(conf)
				break
			}
		}
	}
	if 0 < len(confFile) {
		f, err := os.Open(confFile)
		if err != nil {
			panic(err)
		}
		conf, err := sen.ParseReader(f)
		if err != nil {
			panic(err)
		}
		applyConf(conf)
	}
}

''' + s[j:]
open(p, "w").write(s)
PY
(cd $T/src && go build -o $T/overlay ./cmd/oj) || exit 1
export HOME=$T/home; mkdir -p $T/home $T/w; cd $T/w
w(){ printf '%s' "$2" > ../$1; }
one(){ timeout 20 "$@" 2>&1 < ../stdin | sed "s#$T#DIR#g" | cat -v | tr '\n' '~'; }
r(){ n=$1; shift; printf '%s\t%s\n' "$n" "$(one $T/oj "$@")"; printf 'OVERLAY %s\t%s\n' "$n" "$(one $T/overlay "$@")"; }
home(){ rm -f .oj-config.* ../home/.oj-config.*; [ -n "$1" ] && printf '%s' "$1" > ../home/.oj-config.sen; }
w sen '{sen: true}'; w indent '{format: {indent: 4}}'; w color '{color: true}'; w bright '{bright: true}'
w lazy '{lazy: true}'; w safe '{html-safe: true}'; w conv '{conv: rfc3339}'; w mongo '{mongo: true}'; w disc '{discover: true}'
w pretty '{format: {pretty: "20.1"}}'; w badcolor '{colors: {key: nope}}'; w stdin '{"s":1}'; w in.json '{"a":true}'; w key '{color: true colors: {key: red}}'
I='{"a":true}'
home '{color: false}'
r "f twice, sen last" -f ../indent -f ../sen "$I"
r "f twice, sen first" -f ../sen -f ../indent "$I"
r "f twice, - last" -f ../sen -f - "$I"
r "f twice, - first" -f - -f ../sen "$I"
r "f=file form" -f=../sen "$I"
r "folder given as file" -f ../home "$I"
r "file with a bad color" -f ../badcolor "$I"
r "file input" -f ../sen ../in.json
r "stdin input" -f ../sen
r "-i after" -f ../sen -i 0 "$I"
r "-i before" -i 0 -f ../sen "$I"
r "-c with -f sen" -c -f ../sen "$I"
r "-p with -f sen" -p 80.3 -f ../sen "$I"
r "-x with -f sen" -f ../sen -x a "$I"
r "-a with -f sen" -f ../sen -a '[[set $.asm $.src.a]]' "$I"
r "f lazy" -f ../lazy '{a:b}'
r "f safe" -f ../safe '{"a":"<"}'
r "f mongo" -f ../mongo '{"a":{"$numberLong":"12"}}'
r "f conv" -f ../conv '{"a":"2026-12-25T00:00:00.000Z"}'
r "f discover" -f ../disc 'x' '{"a":true}'
r "f bright" -f ../bright "$I"
r "f pretty" -f ../pretty "$I"
home '{colors: {key: nope}}'
r "home with a bad color, no -f" "$I"
r "home with a bad color, -f sen" -f ../sen "$I"
home '{sen: true}'
r "home file named by -f" -f ../home/.oj-config.sen "$I"
printf '{sen: false}' > .oj-config.sen
r "home file named by -f, folder file too" -f ../home/.oj-config.sen "$I"
home '{color: true colors: {key: red}}'
r "home colors, -f color" -f ../color "$I"
r "home colors, -f sen" -f ../sen "$I"
r "home colors, -f sen -c" -f ../sen -c "$I"
home '{format: {width: 80 depth: 3}}'
r "home pretty, -f sen" -f ../sen '{"a":[1,2]}'
r "home pretty, -f sen -i 0" -f ../sen -i 0 '{"a":[1,2]}'
home '{format: {indent: 0}}'
r "home indent, -f sen" -f ../sen "$I"
home '{lazy: true}'
r "home lazy, -f sen, lazy input" -f ../sen '{a:b}'
home ''
unset HOME
r "HOME not set, -f sen" -f ../sen "$I"
