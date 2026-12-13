window.BENCHMARK_DATA = {
  "lastUpdate": 1797135977610,
  "repoUrl": "https://github.com/moov-io/watchman",
  "entries": {
    "moov-io/watchman OFAC Benchmarks": [
      {
        "commit": {
          "author": {
            "name": "Adam Shannon",
            "username": "adamdecaf",
            "email": "adamkshannon@gmail.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "3138535ab5829db312022f3815d32ba0f0e0d18b",
          "message": "fix(ci): restore multi-arch docker tags (#1023)\n\nBuildx on GitHub-hosted runners attaches provenance attestations, which\nmakes ${VERSION}.amd64 a manifest list. docker manifest create then fails.\nDisable attestations and combine arch tags with imagetools.",
          "timestamp": "2026-11-16T19:44:16Z",
          "url": "https://github.com/moov-io/watchman/commit/3138535ab5829db312022f3815d32ba0f0e0d18b"
        },
        "date": 1794866625476,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 21039530,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 21039530,
            "unit": "ns/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10505395.5,
            "unit": "ns/op\t8635458 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10505395.5,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635458,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7955203,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "148 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7955203,
            "unit": "ns/op",
            "extra": "148 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "148 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "148 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 261431,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4339 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 261431,
            "unit": "ns/op",
            "extra": "4339 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4339 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4339 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2775567554.5,
            "unit": "ns/op\t583514856 B/op\t4748597 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2775567554.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583514856,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748597,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "3f7e2900deac16d7c7ad1964f75f77cadc77e3bd",
          "message": "fix(deps): update module golang.org/x/net to v0.63.0 (#1027)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-17T19:03:04Z",
          "url": "https://github.com/moov-io/watchman/commit/3f7e2900deac16d7c7ad1964f75f77cadc77e3bd"
        },
        "date": 1794948966024,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 25828890,
            "unit": "ns/op\t39928888 B/op\t57160 allocs/op",
            "extra": "45 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 25828890,
            "unit": "ns/op",
            "extra": "45 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928888,
            "unit": "B/op",
            "extra": "45 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "45 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 13295766,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "87 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 13295766,
            "unit": "ns/op",
            "extra": "87 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "87 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "87 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 9785196,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "121 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 9785196,
            "unit": "ns/op",
            "extra": "121 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "121 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "121 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 303076,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "3806 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 303076,
            "unit": "ns/op",
            "extra": "3806 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "3806 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "3806 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3201264458,
            "unit": "ns/op\t583542956 B/op\t4748579 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3201264458,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583542956,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748579,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "b61d6ac387acfa9dca8f72785f5e7a7f2de58625",
          "message": "chore(deps): update ruby/setup-ruby action to v1.341.0 (#1030)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-18T06:22:20Z",
          "url": "https://github.com/moov-io/watchman/commit/b61d6ac387acfa9dca8f72785f5e7a7f2de58625"
        },
        "date": 1795034171889,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23669701.5,
            "unit": "ns/op\t39928889 B/op\t57160 allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23669701.5,
            "unit": "ns/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928889,
            "unit": "B/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10624172,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10624172,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8230890,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "145 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8230890,
            "unit": "ns/op",
            "extra": "145 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "145 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "145 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 255038.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4680 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 255038.5,
            "unit": "ns/op",
            "extra": "4680 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4680 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4680 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2434816913,
            "unit": "ns/op\t583517604 B/op\t4748548 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2434816913,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583517604,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748548,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Adam Shannon",
            "username": "adamdecaf",
            "email": "adamkshannon@gmail.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "9e24240f152e392eb0d9d24cddaf5ac60527761e",
          "message": "feat(lists): store refresh history and expose snapshot APIs (#1018)\n\nOptional MySQL/Postgres storage of downloaded list snapshots after\neach successful refresh. A FIFO worker writes a per-list delta keyed\nby the list file hash from GET /v2/listinfo. Search still uses the\nin-memory corpus. Without a database the new endpoints return 501.\n\nGET /v2/lists, /refs, /entities, and /diff read any stored ref\n(default latest) and the change set between two refs.\n\nRefs #486",
          "timestamp": "2026-11-19T20:23:07Z",
          "url": "https://github.com/moov-io/watchman/commit/9e24240f152e392eb0d9d24cddaf5ac60527761e"
        },
        "date": 1795120564424,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 27422221,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 27422221,
            "unit": "ns/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 14523534.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "74 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 14523534.5,
            "unit": "ns/op",
            "extra": "74 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "74 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "74 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 10277594.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 10277594.5,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 333538,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "3536 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 333538,
            "unit": "ns/op",
            "extra": "3536 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "3536 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "3536 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3296111795.5,
            "unit": "ns/op\t583540496 B/op\t4748544 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3296111795.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583540496,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748544,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "dc78675ecc69f6dc7a55c7fde9237448beba2521",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.124 (#1037)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-20T17:14:34Z",
          "url": "https://github.com/moov-io/watchman/commit/dc78675ecc69f6dc7a55c7fde9237448beba2521"
        },
        "date": 1795205238577,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 21931247,
            "unit": "ns/op\t39928889 B/op\t57160 allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 21931247,
            "unit": "ns/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928889,
            "unit": "B/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 11249628.5,
            "unit": "ns/op\t8635457 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 11249628.5,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635457,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8458876,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8458876,
            "unit": "ns/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 274851.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4270 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 274851.5,
            "unit": "ns/op",
            "extra": "4270 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4270 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4270 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2685675834,
            "unit": "ns/op\t583528104 B/op\t4748512 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2685675834,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583528104,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748512,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "b41f16e186e477b96c6d320ddeb6a1d9d2290e6b",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.126 (#1038)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-21T02:03:45Z",
          "url": "https://github.com/moov-io/watchman/commit/b41f16e186e477b96c6d320ddeb6a1d9d2290e6b"
        },
        "date": 1795288328650,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 20923074,
            "unit": "ns/op\t39928887 B/op\t57160 allocs/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 20923074,
            "unit": "ns/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928887,
            "unit": "B/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "56 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10097013.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10097013.5,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7835210.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7835210.5,
            "unit": "ns/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 256847,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4654 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 256847,
            "unit": "ns/op",
            "extra": "4654 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4654 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4654 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2797249901,
            "unit": "ns/op\t583529640 B/op\t4748539 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2797249901,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583529640,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748539,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "261cd7a5b3954ad80925d5a781ee5841848f4512",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.127 (#1041)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-21T22:08:24Z",
          "url": "https://github.com/moov-io/watchman/commit/261cd7a5b3954ad80925d5a781ee5841848f4512"
        },
        "date": 1795376155157,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 27519584,
            "unit": "ns/op\t39928890 B/op\t57160 allocs/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 27519584,
            "unit": "ns/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928890,
            "unit": "B/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "42 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 13824356.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "76 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 13824356.5,
            "unit": "ns/op",
            "extra": "76 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "76 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "76 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 10633424,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 10633424,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 334965,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "3598 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 334965,
            "unit": "ns/op",
            "extra": "3598 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "3598 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "3598 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3486446261,
            "unit": "ns/op\t583581256 B/op\t4748548 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3486446261,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583581256,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748548,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "0566aa50713cc2b54e2f1cfbb86c74c26ea94baf",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.130 (#1044)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-23T22:38:24Z",
          "url": "https://github.com/moov-io/watchman/commit/0566aa50713cc2b54e2f1cfbb86c74c26ea94baf"
        },
        "date": 1795478010890,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23016426.5,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23016426.5,
            "unit": "ns/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10098724,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "117 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10098724,
            "unit": "ns/op",
            "extra": "117 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "117 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "117 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7742535,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "157 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7742535,
            "unit": "ns/op",
            "extra": "157 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "157 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "157 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 244118,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4888 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 244118,
            "unit": "ns/op",
            "extra": "4888 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4888 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4888 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2422338827.5,
            "unit": "ns/op\t583524856 B/op\t4748515 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2422338827.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583524856,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748515,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "f5a34732793239d01e871a1f0ea6303f03b683f3",
          "message": "chore(deps): update ruby/setup-ruby action to v1.344.0 (#1049)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-24T10:05:24Z",
          "url": "https://github.com/moov-io/watchman/commit/f5a34732793239d01e871a1f0ea6303f03b683f3"
        },
        "date": 1795559078286,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23136378.5,
            "unit": "ns/op\t39928889 B/op\t57160 allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23136378.5,
            "unit": "ns/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928889,
            "unit": "B/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10456850.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10456850.5,
            "unit": "ns/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7876292.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7876292.5,
            "unit": "ns/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 249640,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4780 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 249640,
            "unit": "ns/op",
            "extra": "4780 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4780 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4780 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2444474669,
            "unit": "ns/op\t583544700 B/op\t4748525 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2444474669,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583544700,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748525,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "457876c8a9e3c37a0b91729043886e6581ded3f6",
          "message": "fix(deps): update all (#1079)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-25T03:34:02Z",
          "url": "https://github.com/moov-io/watchman/commit/457876c8a9e3c37a0b91729043886e6581ded3f6"
        },
        "date": 1795642875839,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23661484,
            "unit": "ns/op\t39928889 B/op\t57160 allocs/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23661484,
            "unit": "ns/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928889,
            "unit": "B/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "51 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10416464,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10416464,
            "unit": "ns/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7804351,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7804351,
            "unit": "ns/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 243652.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4893 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 243652.5,
            "unit": "ns/op",
            "extra": "4893 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4893 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4893 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2424770454,
            "unit": "ns/op\t583511588 B/op\t4748530 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2424770454,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583511588,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748530,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "6f6639e18a783873636985e19b96b2548a82c338",
          "message": "fix(deps): update all (#1081)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-26T06:45:08Z",
          "url": "https://github.com/moov-io/watchman/commit/6f6639e18a783873636985e19b96b2548a82c338"
        },
        "date": 1795728530978,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 22300725,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 22300725,
            "unit": "ns/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10273871.5,
            "unit": "ns/op\t8635458 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10273871.5,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635458,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7660262.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7660262.5,
            "unit": "ns/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 242403.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4849 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 242403.5,
            "unit": "ns/op",
            "extra": "4849 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4849 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4849 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2382472741,
            "unit": "ns/op\t583547812 B/op\t4748564 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2382472741,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583547812,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748564,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "b1292f2d2afef5777d95124a5c616a9a35b1ae3d",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.142 (#1082)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-28T00:41:58Z",
          "url": "https://github.com/moov-io/watchman/commit/b1292f2d2afef5777d95124a5c616a9a35b1ae3d"
        },
        "date": 1795896085803,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 21635447,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 21635447,
            "unit": "ns/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10183597,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "120 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10183597,
            "unit": "ns/op",
            "extra": "120 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "120 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "120 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7662528,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7662528,
            "unit": "ns/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "156 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 259392,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4675 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 259392,
            "unit": "ns/op",
            "extra": "4675 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4675 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4675 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2389978642.5,
            "unit": "ns/op\t583486860 B/op\t4748522 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2389978642.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583486860,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748522,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "cb2c2baffeb3fcf55168d80e4e9e0748436b6f9b",
          "message": "chore(deps): update dependency rubyzip to v3.7.1 (#1084)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-29T17:18:27Z",
          "url": "https://github.com/moov-io/watchman/commit/cb2c2baffeb3fcf55168d80e4e9e0748436b6f9b"
        },
        "date": 1795984175265,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23327109.5,
            "unit": "ns/op\t39928889 B/op\t57160 allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23327109.5,
            "unit": "ns/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928889,
            "unit": "B/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10660121,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10660121,
            "unit": "ns/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8056797.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8056797.5,
            "unit": "ns/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 271219,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4592 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 271219,
            "unit": "ns/op",
            "extra": "4592 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4592 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4592 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2456469961,
            "unit": "ns/op\t583524340 B/op\t4748544 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2456469961,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 583524340,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4748544,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "ba4314a20e02d9fcf04132b12d757e2073edd1e6",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.147 (#1093)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-11-30T23:51:02Z",
          "url": "https://github.com/moov-io/watchman/commit/ba4314a20e02d9fcf04132b12d757e2073edd1e6"
        },
        "date": 1796089962356,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23664137,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23664137,
            "unit": "ns/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "50 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 11060832,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 11060832,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8021321,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "150 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8021321,
            "unit": "ns/op",
            "extra": "150 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "150 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "150 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 248852.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4789 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 248852.5,
            "unit": "ns/op",
            "extra": "4789 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4789 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4789 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2360213660,
            "unit": "ns/op\t584980992 B/op\t4804716 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2360213660,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 584980992,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4804716,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "e73c9c44ccfc668621b0a72fdd5666bff928d547",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.156 (#1099)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-02T05:32:17Z",
          "url": "https://github.com/moov-io/watchman/commit/e73c9c44ccfc668621b0a72fdd5666bff928d547"
        },
        "date": 1796208538987,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 27007905,
            "unit": "ns/op\t39928892 B/op\t57160 allocs/op",
            "extra": "40 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 27007905,
            "unit": "ns/op",
            "extra": "40 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928892,
            "unit": "B/op",
            "extra": "40 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "40 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 14260255,
            "unit": "ns/op\t8635457 B/op\t43803 allocs/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 14260255,
            "unit": "ns/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635457,
            "unit": "B/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 10953341.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "98 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 10953341.5,
            "unit": "ns/op",
            "extra": "98 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "98 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "98 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 330436,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "3800 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 330436,
            "unit": "ns/op",
            "extra": "3800 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "3800 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "3800 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3362185764.5,
            "unit": "ns/op\t584974768 B/op\t4804726 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3362185764.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 584974768,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 4804726,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "226587cf8d5c6dc50347d5622cbd0cc8e8cba6dc",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.163 (#1105)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-03T09:19:05Z",
          "url": "https://github.com/moov-io/watchman/commit/226587cf8d5c6dc50347d5622cbd0cc8e8cba6dc"
        },
        "date": 1796310258056,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 22755571.5,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 22755571.5,
            "unit": "ns/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10319789,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10319789,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7870082,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7870082,
            "unit": "ns/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "152 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 234115.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "5172 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 234115.5,
            "unit": "ns/op",
            "extra": "5172 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "5172 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "5172 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2355748794.5,
            "unit": "ns/op\t587655012 B/op\t5009462 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2355748794.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587655012,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009462,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "088846e6eb183176d1043ce2a0473b486eca28bd",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.173 (#1115)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-04T18:37:03Z",
          "url": "https://github.com/moov-io/watchman/commit/088846e6eb183176d1043ce2a0473b486eca28bd"
        },
        "date": 1796417373487,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 21207933.5,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 21207933.5,
            "unit": "ns/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 11301674,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "102 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 11301674,
            "unit": "ns/op",
            "extra": "102 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "102 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "102 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8438459,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "141 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8438459,
            "unit": "ns/op",
            "extra": "141 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "141 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "141 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 255621.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4978 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 255621.5,
            "unit": "ns/op",
            "extra": "4978 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4978 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4978 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2710277767,
            "unit": "ns/op\t587658312 B/op\t5009470 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2710277767,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587658312,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009470,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "9f2e011adf51e5363ea239e896c7a2d8ed9587a3",
          "message": "fix(deps): update module github.com/dongri/phonenumber to v0.1.14 (#1118)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-05T09:41:06Z",
          "url": "https://github.com/moov-io/watchman/commit/9f2e011adf51e5363ea239e896c7a2d8ed9587a3"
        },
        "date": 1796502335859,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 22176432.5,
            "unit": "ns/op\t39928888 B/op\t57160 allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 22176432.5,
            "unit": "ns/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928888,
            "unit": "B/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "54 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10373104.5,
            "unit": "ns/op\t8635458 B/op\t43803 allocs/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10373104.5,
            "unit": "ns/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635458,
            "unit": "B/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "116 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7749949.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7749949.5,
            "unit": "ns/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "153 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 239103,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "5288 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 239103,
            "unit": "ns/op",
            "extra": "5288 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "5288 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "5288 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2328140785,
            "unit": "ns/op\t587630640 B/op\t5009430 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2328140785,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587630640,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009430,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "57cdd50b279ffc8183405ccdf358734cbf9b1bdd",
          "message": "fix(deps): update module fyne.io/fyne/v2 to v2.8.4 (#1121)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-06T15:02:23Z",
          "url": "https://github.com/moov-io/watchman/commit/57cdd50b279ffc8183405ccdf358734cbf9b1bdd"
        },
        "date": 1796588916612,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 27462239,
            "unit": "ns/op\t39928890 B/op\t57160 allocs/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 27462239,
            "unit": "ns/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928890,
            "unit": "B/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 14193756.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 14193756.5,
            "unit": "ns/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "79 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 10521954.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 10521954.5,
            "unit": "ns/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "99 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 349199,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "3206 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 349199,
            "unit": "ns/op",
            "extra": "3206 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "3206 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "3206 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3334349878.5,
            "unit": "ns/op\t587669816 B/op\t5009455 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3334349878.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587669816,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009455,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "51a61db93db0636afb9af6e2e06369dda8363e32",
          "message": "fix(deps): update all (#1122)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-07T23:59:19Z",
          "url": "https://github.com/moov-io/watchman/commit/51a61db93db0636afb9af6e2e06369dda8363e32"
        },
        "date": 1796694931373,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 22789198,
            "unit": "ns/op\t39928890 B/op\t57160 allocs/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 22789198,
            "unit": "ns/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928890,
            "unit": "B/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10531182.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10531182.5,
            "unit": "ns/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "100 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7920089.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "151 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7920089.5,
            "unit": "ns/op",
            "extra": "151 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "151 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "151 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 254878.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4648 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 254878.5,
            "unit": "ns/op",
            "extra": "4648 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4648 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4648 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2360708169.5,
            "unit": "ns/op\t587689584 B/op\t5009448 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2360708169.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587689584,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009448,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Allison Piovani",
            "username": "piovani",
            "email": "apiovani25@gmail.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "53c49a1e4d0ef05c58636a3e654eeb952d821009",
          "message": "chore(search): drop json tags on unexported coverage fields (#1140)",
          "timestamp": "2026-12-08T22:46:59Z",
          "url": "https://github.com/moov-io/watchman/commit/53c49a1e4d0ef05c58636a3e654eeb952d821009"
        },
        "date": 1796773471751,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 23476524,
            "unit": "ns/op\t39928888 B/op\t57160 allocs/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 23476524,
            "unit": "ns/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928888,
            "unit": "B/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10474970,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10474970,
            "unit": "ns/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8090072.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8090072.5,
            "unit": "ns/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "147 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 249621,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4897 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 249621,
            "unit": "ns/op",
            "extra": "4897 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4897 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4897 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2399270366.5,
            "unit": "ns/op\t587684544 B/op\t5009457 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2399270366.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587684544,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009457,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "6131293d93a0feed15219cf7742ed864cc7dc24b",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.196 (#1147)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-09T20:28:57Z",
          "url": "https://github.com/moov-io/watchman/commit/6131293d93a0feed15219cf7742ed864cc7dc24b"
        },
        "date": 1796871616450,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 21815898.5,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 21815898.5,
            "unit": "ns/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 12196992,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 12196992,
            "unit": "ns/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8848629.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "136 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8848629.5,
            "unit": "ns/op",
            "extra": "136 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "136 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "136 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 276934,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4378 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 276934,
            "unit": "ns/op",
            "extra": "4378 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4378 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4378 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2746374901.5,
            "unit": "ns/op\t587687268 B/op\t5009464 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2746374901.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587687268,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009464,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "fdfdbcf6d8e19ad8f28e2de283683d2c83f55d66",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.201 (#1151)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-11T03:35:02Z",
          "url": "https://github.com/moov-io/watchman/commit/fdfdbcf6d8e19ad8f28e2de283683d2c83f55d66"
        },
        "date": 1796968429756,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 21068172.5,
            "unit": "ns/op\t39928884 B/op\t57160 allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 21068172.5,
            "unit": "ns/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928884,
            "unit": "B/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "55 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 11222163.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 11222163.5,
            "unit": "ns/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "97 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 8549138.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 8549138.5,
            "unit": "ns/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "142 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 278805.5,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "4544 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 278805.5,
            "unit": "ns/op",
            "extra": "4544 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "4544 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "4544 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2747158388.5,
            "unit": "ns/op\t587654924 B/op\t5009409 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2747158388.5,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587654924,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009409,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "fc43169ba51ba40b427f427ca283b0db95b280b5",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.206 (#1155)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-12T02:44:38Z",
          "url": "https://github.com/moov-io/watchman/commit/fc43169ba51ba40b427f427ca283b0db95b280b5"
        },
        "date": 1797054659658,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 22801559,
            "unit": "ns/op\t39928886 B/op\t57160 allocs/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 22801559,
            "unit": "ns/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928886,
            "unit": "B/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "52 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 10347985.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 10347985.5,
            "unit": "ns/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "114 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 7685352.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 7685352.5,
            "unit": "ns/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "154 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 236312,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "5106 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 236312,
            "unit": "ns/op",
            "extra": "5106 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "5106 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "5106 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 2342507085,
            "unit": "ns/op\t587652728 B/op\t5009445 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 2342507085,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587652728,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009445,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "renovate[bot]",
            "username": "renovate[bot]",
            "email": "29139614+renovate[bot]@users.noreply.github.com"
          },
          "committer": {
            "name": "GitHub",
            "username": "web-flow",
            "email": "noreply@github.com"
          },
          "id": "865a9d63c7ef3e6e5af491f8c2d5925741b385a7",
          "message": "fix(deps): update module github.com/openrouterteam/go-sdk to v0.9.209 (#1158)\n\nCo-authored-by: renovate[bot] <29139614+renovate[bot]@users.noreply.github.com>",
          "timestamp": "2026-12-13T02:26:15Z",
          "url": "https://github.com/moov-io/watchman/commit/865a9d63c7ef3e6e5af491f8c2d5925741b385a7"
        },
        "date": 1797135976944,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkReader/SDN",
            "value": 26983841.5,
            "unit": "ns/op\t39928890 B/op\t57160 allocs/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - ns/op",
            "value": 26983841.5,
            "unit": "ns/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - B/op",
            "value": 39928890,
            "unit": "B/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/SDN - allocs/op",
            "value": 57160,
            "unit": "allocs/op",
            "extra": "44 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses",
            "value": 13684183.5,
            "unit": "ns/op\t8635456 B/op\t43803 allocs/op",
            "extra": "86 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - ns/op",
            "value": 13684183.5,
            "unit": "ns/op",
            "extra": "86 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - B/op",
            "value": 8635456,
            "unit": "B/op",
            "extra": "86 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Addresses - allocs/op",
            "value": 43803,
            "unit": "allocs/op",
            "extra": "86 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities",
            "value": 10733758.5,
            "unit": "ns/op\t6164544 B/op\t31188 allocs/op",
            "extra": "111 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - ns/op",
            "value": 10733758.5,
            "unit": "ns/op",
            "extra": "111 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - B/op",
            "value": 6164544,
            "unit": "B/op",
            "extra": "111 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/AlternateIdentities - allocs/op",
            "value": 31188,
            "unit": "allocs/op",
            "extra": "111 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments",
            "value": 325389,
            "unit": "ns/op\t190872 B/op\t140 allocs/op",
            "extra": "3718 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - ns/op",
            "value": 325389,
            "unit": "ns/op",
            "extra": "3718 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - B/op",
            "value": 190872,
            "unit": "B/op",
            "extra": "3718 times\n2 procs"
          },
          {
            "name": "BenchmarkReader/Comments - allocs/op",
            "value": 140,
            "unit": "allocs/op",
            "extra": "3718 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3461174094,
            "unit": "ns/op\t587679632 B/op\t5009490 allocs/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3461174094,
            "unit": "ns/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 587679632,
            "unit": "B/op",
            "extra": "1 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 5009490,
            "unit": "allocs/op",
            "extra": "1 times\n2 procs"
          }
        ]
      }
    ]
  }
}