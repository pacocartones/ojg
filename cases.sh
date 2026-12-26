go build -o /tmp/oj-$$ ./cmd/oj || { printf 'build\tfailed\n'; exit 0; }
oj=/tmp/oj-$$
c() { # name, config, args...
  n="$1"; conf="$2"; shift 2
  h=$(mktemp -d); d=$(mktemp -d)
  [ "$conf" = none ] || printf '%s' "$conf" > "$h/.oj-config.sen"
  out=$(cd "$d" && HOME="$h" "$oj" "$@" 2>&1 </dev/null; echo "exit $?")
  printf '%s\t%s\n' "$n" "$(printf '%s' "$out" | sed 's/\x1b/ESC/g' | tr '\n' '~')"
}
D='{"a":true}'
H='{html: {key: "<b>" no-color: "</b>"}}'
A='{conv: rfc3339 html: {syntax:"<s>" key:"<k>" null:"<n>" bool:"<b>" number:"<i>" string:"<q>" time:"<t>" no-color:"</>"}}'
AI='[{"a":null},true,1,"x","2026-12-25T00:00:00Z"]'
C='{color: true colors: {key: red}}'
B='{bright: true colors: {key: red}}'
help=$($oj -help-config | sed -n '/^{/,$p')
sample=$(cat cmd/oj/oj-config.sen)
for f in "" -c -b "-b -c" -html "-html -c" "-html -b" "-sen" "-sen -c" "-sen -b" "-sen -html" "-sen -html -b" "-p 80.3" "-p 80.3 -html -c" "-p 80.3 -html -b" "-p 80.3 -b"; do
  c "no config, [$f]" none -i 0 $f "$D"
  c "html key, [$f]" "$H" -i 0 $f "$D"
  c "colors key red, color, [$f]" "$C" -i 0 $f "$D"
  c "colors key red, bright, [$f]" "$B" -i 0 $f "$D"
done
for f in "-html -c" "-html -b" "-html -sen"; do c "all html, [$f]" "$A" -i 0 $f "$AI"; done
for f in "" "-i 0" -html "-i 0 -html"; do
  c "help text, [$f]" "$help" $f '{"a":{"b":[1,2,3]},"c":null}' 
  c "sample file, [$f]" "$sample" $f '{"a":{"b":[1,2,3]},"c":null}'
done
c "help text, one member" "$help" -i 0 -html "$D"
c "html null value" '{html: {key: null}}' -i 0 -html -c "$D"
c "html empty value" '{html: {key: ""}}' -i 0 -html -c "$D"
c "html number value" '{html: {key: 3}}' -i 0 -html -c "$D"
c "html is true" '{html: true}' -i 0 -c "$D"
c "html is a list" '{html: [1]}' -i 0 -html -c "$D"
c "html unknown name" '{html: {other: "<b>"}}' -i 0 -html -c "$D"
c "html list value" "{html: {key: [1]}}" -i 0 -html -c "$D"
c "html color name" '{html: {key: red}}' -i 0 -html -c "$D"
c "colors bad name" '{colors: {key: pink}}' -i 0 -c "$D"
c "colors time" '{color: true conv: rfc3339 colors: {time: red}}' -i 0 '["2026-12-25T00:00:00Z"]'
c "colors and html, -html -c" '{colors: {key: red} html: {key: "<b>"}}' -i 0 -html -c "$D"
c "colors only, -html -c" '{colors: {key: red}}' -i 0 -html -c "$D"
c "empty config" '' -i 0 -html -c "$D"
c "broken config" '{html: ' -i 0 -html -c "$D"
c "escape, -html -b" none -i 0 -html -b '{"a":"<x>"}'
c "escape, -html -b html config" "$H" -i 0 -html -b '{"a":"<x>"}'
c "pretty number 80.3" '{format: {pretty: 80.3}}' -i 0 "$D"
c "pretty string 80.3" '{format: {pretty: "80.3"}}' -i 0 "$D"
c "sort, -html -b -s" "$H" -i 0 -html -b -s '{"b":1,"a":2}'
c "omit, -html -b -o" "$H" -i 0 -html -b -o '{"b":1,"a":null}'
c "two documents" "$H" -i 0 -html -b -z '{a:1}{b:2}'
for f in "" -c -b "-html -c" "-html -b" "-html -sen -c"; do
  c "dig annotate, [$f]" none -i 0 $f -dig -annotate -x a "$D"
  c "dig annotate, html config, [$f]" "$H" -i 0 $f -dig -annotate -x a "$D"
  h=$(mktemp -d); printf '%s' "$H" > "$h/.oj-config.sen"; printf '%s' "$D" > "$h/in.json"
  out=$(cd "$h" && HOME="$h" "$oj" -i 0 $f -dig -annotate -x a in.json 2>&1; echo "exit $?")
  printf '%s\t%s\n' "dig annotate, file, html config, [$f]" "$(printf '%s' "$out" | sed 's/\x1b/ESC/g' | tr '\n' '~')"
done
