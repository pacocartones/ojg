set -e
B=04a525f1e7032c8f466b957aee942564bc375eff; F=d06113609f5b8ab25cd61b2af0d5071dfc234214
git show $B:sen/tokenizer.go > /tmp/base.go; git show $F:sen/tokenizer.go > /tmp/fix.go
# control: the same field and the same store as the fix, compared with nothing
perl -0pe 's/(\tmode      string\n)/$1\tquote     byte\n/; s/(case valQuote:\n)/$1\t\t\tt.quote = b\n/' /tmp/base.go > /tmp/control.go
# local variable
perl -0pe 's/\t\t\tt\.quote = b\n\t\t\tstart := off \+ 1\n/\t\t\tq := b\n\t\t\tt.quote = q\n\t\t\tstart := off + 1\n/; s/off \+= i\n\t\t\tif b == t\.quote/off += i\n\t\t\tif b == q/' /tmp/fix.go > /tmp/local.go
# read the opening quote from buf after the loop; store it only on the slow path
perl -0pe 's/\t\t\tt\.quote = b\n\t\t\tstart := off \+ 1\n\t\t\tif len\(buf\) <= start \{\n/\t\t\tstart := off + 1\n\t\t\tif len(buf) <= start {\n\t\t\t\tt.quote = b\n/; s/off \+= i\n\t\t\tif b == t\.quote \{\n(.*?)\} else \{\n/off += i\n\t\t\tif b == buf[start-1] {\n$1} else {\n\t\t\t\tt.quote = buf[start-1]\n/s' /tmp/fix.go > /tmp/open.go
# index loop: b is set once, after the loop
V="base control fix local open"
for v in $V; do echo "== $v"; diff /tmp/base.go /tmp/$v.go || true; cp /tmp/$v.go sen/tokenizer.go; gofmt -l sen; go test -c -o /tmp/$v.bin ./sen; V=$v /tmp/$v.bin -test.run R79Token; done
for v in local open; do cp /tmp/$v.go sen/tokenizer.go; git show $F:sen/tokenizer_test.go > sen/tokenizer_test.go; echo "TEST $v"; go test -count=1 -cover ./sen; done
for i in 1 2 3 4 5; do for v in $V; do /tmp/$v.bin -test.run none -test.bench R79 -test.benchtime 80ms | grep ns/op | sed "s/^/$v /"; done; done
