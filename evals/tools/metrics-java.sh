#!/bin/sh
# usage: metrics-java.sh <grade-dir> <letter>...   (Gradle or Maven; Testcontainers tests need Docker running)
# Lint uses PMD when installed (brew install pmd); otherwise that section is skipped.
G=$(cd "$1" && pwd); shift
for t in "$@"; do
  w=/tmp/eval-metrics-$t; rm -rf "${w:?}"; cp -R "$G/$t" "$w"
  ( cd "$w"
    echo "## $t"
    if [ -x ./gradlew ]; then
      ./gradlew --no-daemon clean check > "$w.build" 2>&1; echo "gradle check exit $?"
      res=$(find . -path '*/build/test-results/*' -name 'TEST-*.xml')
    elif [ -f pom.xml ]; then
      mvn -q -B clean verify > "$w.build" 2>&1; echo "mvn verify exit $?"
      res=$(find . -path '*/target/*-reports/*' -name 'TEST-*.xml')
    else
      echo "no gradlew or pom.xml"; res=
    fi
    tail -15 "$w.build"
    echo "tests (from JUnit XML):"
    [ -n "$res" ] && cat $res | grep -oE '<testsuite [^>]*' | awk '{for(i=1;i<=NF;i++){split($i,a,"=");gsub(/"/,"",a[2]);if(a[1]~/^(tests|failures|errors|skipped)$/)s[a[1]]+=a[2]}} END{for(k in s)print "  "k, s[k]}'
    echo "coverage: jacoco reports, if the build makes them:"; find . -path '*jacoco*' -name '*.csv' | head -3 | while read f; do awk -F, 'NR>1{m+=$4;c+=$5} END{if(m+c)printf "  %s line %.1f%%\n", FILENAME, 100*c/(m+c)}' "$f"; done
    echo "production lines:"; find . -path '*/src/main/*' -name '*.java' | xargs wc -l 2>/dev/null | tail -1
    echo "test lines:"; find . -path '*/src/test/*' -name '*.java' | xargs wc -l 2>/dev/null | tail -1
    echo "largest production files:"; find . -path '*/src/main/*' -name '*.java' | xargs wc -l 2>/dev/null | sort -rn | sed -n '2,8p'
    if command -v pmd >/dev/null; then
      pmd check --no-progress -f text -R rulesets/java/quickstart.xml -d "$(find . -path '*/src/main/java' -type d | paste -sd, -)" > "$G/metrics/$t-lint.txt" 2>/dev/null
      echo "PMD quickstart findings, production, by rule:"; grep -oE '[A-Za-z]+:\s' "$G/metrics/$t-lint.txt" | sort | uniq -c | sort -rn | head -15
    fi
  ) > "$G/metrics/$t.txt" 2>&1
done
