KM=3ef8231de72a19039ae9d7c4a3fdd0eb862f5a2b
BC=42c96d9757a2aa45ee92e7b7238d76de88e05405
m() { # name, head, file, package, test, python expression on s
  git checkout -q -f "$2"
  python3 - "$3" "$6" <<'P'
import sys
f, e = sys.argv[1:]
s = open(f).read()
n = eval(e)
assert n != s, 'the mutant changes nothing'
open(f, 'w').write(n)
P
  if go vet -unsafeptr=false "$4" >/dev/null 2>vet.txt; then v=compiles; else v="VET $(head -3 vet.txt)"; fi
  if go test -count=1 -run "$5" "$4" >out.txt 2>&1; then r=SURVIVES; else r=killed; fi
  echo "mutant $1: $r, $v: $(grep -m2 -E 'expect:|actual:' out.txt | tr -s ' \n' ' ')"
  rm -f out.txt vet.txt
}
T='TestExprModifyKeyedFilter|TestExprRemoveAfterKeyedFilter'
# In the filter branch only: the text after "case *Filter".
m 'KM1 lazy matches' $KM jp/modify.go ./jp "$T" "s.replace('return kv\n\t\t\t\t\t}, data, one)','return kv\n\t\t\t\t\t}, data, true)')"
m 'KM1 no stop after one' $KM jp/modify.go ./jp "$T" "(lambda a,b: a+'case *Filter:'+b.replace('tv.SetValueForKey(k, nv)\n\t\t\t\t\t\t\t\tif one && changed','tv.SetValueForKey(k, nv)\n\t\t\t\t\t\t\t\tif false && one',1))(*s.split('case *Filter:',1))"
m 'KM1 no match check' $KM jp/modify.go ./jp "$T" "(lambda a,b: a+'case Keyed:\n\t\t\t\t\tkeys'+b.replace('if tf.matched(matches, i, v, data) {','if tf.matched(matches, i, v, data) || true {',1))(*s.split('case Keyed:\n\t\t\t\t\tkeys',1))"
m 'KM1 changed ignored' $KM jp/modify.go ./jp "$T" "(lambda a,b: a+'case Keyed:\n\t\t\t\t\tkeys'+b.replace('nv, changed := modifier(v); changed {','nv, changed := modifier(v); changed || true {',1).replace('if one && changed','if one',1))(*s.split('case Keyed:\n\t\t\t\t\tkeys',1))"
T='TestTokenizerBlockComment$'
m 'BC1 colon not asked for' $BC sen/tokenizer.go ./sen "$T" "s.replace('if t.mode == colonMap {','if false {')"
m 'BC1 newline: no line count' $BC sen/tokenizer.go ./sen "$T" "s.replace('case cskipNewline:\n\t\t\tt.line++','case cskipNewline:')"
m 'BC1 newline: no offset' $BC sen/tokenizer.go ./sen "$T" "s.replace('t.line++\n\t\t\tt.noff = off\n\t\t\tt.mode = ccommentMap','t.line++\n\t\t\tt.mode = ccommentMap')"
m 'BC1 newline: mode kept' $BC sen/tokenizer.go ./sen "$T" "s.replace('t.noff = off\n\t\t\tt.mode = ccommentMap','t.noff = off')"
m 'BC1 star then other: mode kept' $BC sen/tokenizer.go ./sen "$T" "s.replace('back to ccomment\n\t\t\tt.mode = ccommentMap','back to ccomment')"
m 'BC1 no start' $BC sen/tokenizer.go ./sen "$T" "s.replace('case ccommentStart:\n\t\t\tt.mode = ccommentMap','case ccommentStart:')"
m 'BC1 no end' $BC sen/tokenizer.go ./sen "$T" "s.replace('case ccommentEnd:\n\t\t\tt.mode = ccommentEndMap','case ccommentEnd:')"
m 'BC1 open comment accepted' $BC sen/tokenizer.go ./sen "$T" "s.replace('\t\tcase \'C\': // block comment\n\t\t\tt.newError(len(buf), \"incomplete JSON\")\n','')"
git checkout -q -f $BC; echo "gofmt BC1: [$(gofmt -l sen jp)]"; git checkout -q -f $KM; echo "gofmt KM1: [$(gofmt -l sen jp)]"
go test -count=1 -coverprofile=c.out ./jp | tail -1; git checkout -q -f $BC; go test -count=1 -coverprofile=c.out ./sen | tail -1
# Both pieces together, and the tests of develop on each.
git -c user.name=x -c user.email=x@x merge -q --no-edit $KM && go test ./... 2>&1 | tail -12
