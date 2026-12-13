window.BENCHMARK_DATA = {
  "lastUpdate": 1797135995642,
  "repoUrl": "https://github.com/moov-io/watchman",
  "entries": {
    "moov-io/watchman CSL US Benchmarks": [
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
        "date": 1794866642565,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 40933669,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 40933669,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4409444.5,
            "unit": "ns/op\t2100438 B/op\t11479 allocs/op",
            "extra": "271 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4409444.5,
            "unit": "ns/op",
            "extra": "271 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2100438,
            "unit": "B/op",
            "extra": "271 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11479,
            "unit": "allocs/op",
            "extra": "271 times\n2 procs"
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
        "date": 1794948983729,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 48493169,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 48493169,
            "unit": "ns/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 5269468,
            "unit": "ns/op\t2098508 B/op\t11478 allocs/op",
            "extra": "228 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 5269468,
            "unit": "ns/op",
            "extra": "228 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2098508,
            "unit": "B/op",
            "extra": "228 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11478,
            "unit": "allocs/op",
            "extra": "228 times\n2 procs"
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
        "date": 1795034188217,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 41750179.5,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 41750179.5,
            "unit": "ns/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4090869,
            "unit": "ns/op\t2102234 B/op\t11482 allocs/op",
            "extra": "292 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4090869,
            "unit": "ns/op",
            "extra": "292 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2102234,
            "unit": "B/op",
            "extra": "292 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11482,
            "unit": "allocs/op",
            "extra": "292 times\n2 procs"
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
        "date": 1795120582371,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 50788404,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 50788404,
            "unit": "ns/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 5593545.5,
            "unit": "ns/op\t2100704 B/op\t11479 allocs/op",
            "extra": "216 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 5593545.5,
            "unit": "ns/op",
            "extra": "216 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2100704,
            "unit": "B/op",
            "extra": "216 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11479,
            "unit": "allocs/op",
            "extra": "216 times\n2 procs"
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
        "date": 1795205255867,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 39975824,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 39975824,
            "unit": "ns/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4374861.5,
            "unit": "ns/op\t2099394 B/op\t11479 allocs/op",
            "extra": "274 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4374861.5,
            "unit": "ns/op",
            "extra": "274 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2099394,
            "unit": "B/op",
            "extra": "274 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11479,
            "unit": "allocs/op",
            "extra": "274 times\n2 procs"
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
        "date": 1795288345685,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 40160182.5,
            "unit": "ns/op\t58558220 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 40160182.5,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558220,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4353233,
            "unit": "ns/op\t2100347 B/op\t11479 allocs/op",
            "extra": "272 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4353233,
            "unit": "ns/op",
            "extra": "272 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2100347,
            "unit": "B/op",
            "extra": "272 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11479,
            "unit": "allocs/op",
            "extra": "272 times\n2 procs"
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
        "date": 1795376173064,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 53509886.5,
            "unit": "ns/op\t58558220 B/op\t46933 allocs/op",
            "extra": "21 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 53509886.5,
            "unit": "ns/op",
            "extra": "21 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558220,
            "unit": "B/op",
            "extra": "21 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "21 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 5669394,
            "unit": "ns/op\t2099242 B/op\t11479 allocs/op",
            "extra": "211 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 5669394,
            "unit": "ns/op",
            "extra": "211 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2099242,
            "unit": "B/op",
            "extra": "211 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11479,
            "unit": "allocs/op",
            "extra": "211 times\n2 procs"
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
        "date": 1795478028734,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 39786167,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 39786167,
            "unit": "ns/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4054062,
            "unit": "ns/op\t2103956 B/op\t11482 allocs/op",
            "extra": "294 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4054062,
            "unit": "ns/op",
            "extra": "294 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2103956,
            "unit": "B/op",
            "extra": "294 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11482,
            "unit": "allocs/op",
            "extra": "294 times\n2 procs"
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
        "date": 1795559094936,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 42000617.5,
            "unit": "ns/op\t58558217 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 42000617.5,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558217,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4171667,
            "unit": "ns/op\t2103204 B/op\t11482 allocs/op",
            "extra": "286 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4171667,
            "unit": "ns/op",
            "extra": "286 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2103204,
            "unit": "B/op",
            "extra": "286 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11482,
            "unit": "allocs/op",
            "extra": "286 times\n2 procs"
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
        "date": 1795642892471,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 40898532,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 40898532,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3901298.5,
            "unit": "ns/op\t2101984 B/op\t11481 allocs/op",
            "extra": "308 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3901298.5,
            "unit": "ns/op",
            "extra": "308 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2101984,
            "unit": "B/op",
            "extra": "308 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11481,
            "unit": "allocs/op",
            "extra": "308 times\n2 procs"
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
        "date": 1795728547511,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 40527982.5,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 40527982.5,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4021238.5,
            "unit": "ns/op\t2103072 B/op\t11482 allocs/op",
            "extra": "298 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4021238.5,
            "unit": "ns/op",
            "extra": "298 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2103072,
            "unit": "B/op",
            "extra": "298 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11482,
            "unit": "allocs/op",
            "extra": "298 times\n2 procs"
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
        "date": 1795896103107,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 37404299,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 37404299,
            "unit": "ns/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3898640,
            "unit": "ns/op\t2103394 B/op\t11482 allocs/op",
            "extra": "307 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3898640,
            "unit": "ns/op",
            "extra": "307 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2103394,
            "unit": "B/op",
            "extra": "307 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11482,
            "unit": "allocs/op",
            "extra": "307 times\n2 procs"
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
        "date": 1795984191810,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 41578468,
            "unit": "ns/op\t58558220 B/op\t46933 allocs/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 41578468,
            "unit": "ns/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558220,
            "unit": "B/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3950028,
            "unit": "ns/op\t2101300 B/op\t11481 allocs/op",
            "extra": "302 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3950028,
            "unit": "ns/op",
            "extra": "302 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2101300,
            "unit": "B/op",
            "extra": "302 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11481,
            "unit": "allocs/op",
            "extra": "302 times\n2 procs"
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
        "date": 1796089979827,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 41049853.5,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 41049853.5,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3844179.5,
            "unit": "ns/op\t2109278 B/op\t11514 allocs/op",
            "extra": "312 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3844179.5,
            "unit": "ns/op",
            "extra": "312 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2109278,
            "unit": "B/op",
            "extra": "312 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11514,
            "unit": "allocs/op",
            "extra": "312 times\n2 procs"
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
        "date": 1796208556211,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 51739423.5,
            "unit": "ns/op\t58558222 B/op\t46933 allocs/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 51739423.5,
            "unit": "ns/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558222,
            "unit": "B/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "22 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 5439070,
            "unit": "ns/op\t2102754 B/op\t11510 allocs/op",
            "extra": "220 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 5439070,
            "unit": "ns/op",
            "extra": "220 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2102754,
            "unit": "B/op",
            "extra": "220 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11510,
            "unit": "allocs/op",
            "extra": "220 times\n2 procs"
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
        "date": 1796310274959,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 39272167.5,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 39272167.5,
            "unit": "ns/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3810969.5,
            "unit": "ns/op\t2109122 B/op\t11570 allocs/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3810969.5,
            "unit": "ns/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2109122,
            "unit": "B/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11570,
            "unit": "allocs/op",
            "extra": "314 times\n2 procs"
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
        "date": 1796417391089,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 40033486.5,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 40033486.5,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4590622,
            "unit": "ns/op\t2105586 B/op\t11566 allocs/op",
            "extra": "261 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4590622,
            "unit": "ns/op",
            "extra": "261 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2105586,
            "unit": "B/op",
            "extra": "261 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11566,
            "unit": "allocs/op",
            "extra": "261 times\n2 procs"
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
        "date": 1796502353053,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 38017340,
            "unit": "ns/op\t58558220 B/op\t46933 allocs/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 38017340,
            "unit": "ns/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558220,
            "unit": "B/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "31 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3961568,
            "unit": "ns/op\t2109558 B/op\t11570 allocs/op",
            "extra": "303 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3961568,
            "unit": "ns/op",
            "extra": "303 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2109558,
            "unit": "B/op",
            "extra": "303 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11570,
            "unit": "allocs/op",
            "extra": "303 times\n2 procs"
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
        "date": 1796588934264,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 49302727,
            "unit": "ns/op\t58558220 B/op\t46933 allocs/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 49302727,
            "unit": "ns/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558220,
            "unit": "B/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "24 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 5274317.5,
            "unit": "ns/op\t2102496 B/op\t11566 allocs/op",
            "extra": "228 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 5274317.5,
            "unit": "ns/op",
            "extra": "228 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2102496,
            "unit": "B/op",
            "extra": "228 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11566,
            "unit": "allocs/op",
            "extra": "228 times\n2 procs"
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
        "date": 1796694948618,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 38818917.5,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 38818917.5,
            "unit": "ns/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3818962,
            "unit": "ns/op\t2109905 B/op\t11570 allocs/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3818962,
            "unit": "ns/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2109905,
            "unit": "B/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11570,
            "unit": "allocs/op",
            "extra": "314 times\n2 procs"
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
        "date": 1796773488827,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 40724457,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 40724457,
            "unit": "ns/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "28 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3816293.5,
            "unit": "ns/op\t2109780 B/op\t11570 allocs/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3816293.5,
            "unit": "ns/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2109780,
            "unit": "B/op",
            "extra": "314 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11570,
            "unit": "allocs/op",
            "extra": "314 times\n2 procs"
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
        "date": 1796871633400,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 41803883,
            "unit": "ns/op\t58558226 B/op\t46933 allocs/op",
            "extra": "26 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 41803883,
            "unit": "ns/op",
            "extra": "26 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558226,
            "unit": "B/op",
            "extra": "26 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "26 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4837279.5,
            "unit": "ns/op\t2106140 B/op\t11567 allocs/op",
            "extra": "249 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4837279.5,
            "unit": "ns/op",
            "extra": "249 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2106140,
            "unit": "B/op",
            "extra": "249 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11567,
            "unit": "allocs/op",
            "extra": "249 times\n2 procs"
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
        "date": 1796968447105,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 41485392.5,
            "unit": "ns/op\t58558218 B/op\t46933 allocs/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 41485392.5,
            "unit": "ns/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558218,
            "unit": "B/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "27 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 4712592,
            "unit": "ns/op\t2106119 B/op\t11567 allocs/op",
            "extra": "254 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 4712592,
            "unit": "ns/op",
            "extra": "254 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2106119,
            "unit": "B/op",
            "extra": "254 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11567,
            "unit": "allocs/op",
            "extra": "254 times\n2 procs"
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
        "date": 1797054676796,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 39365777.5,
            "unit": "ns/op\t58558216 B/op\t46933 allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 39365777.5,
            "unit": "ns/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558216,
            "unit": "B/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "30 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 3991940.5,
            "unit": "ns/op\t2108218 B/op\t11570 allocs/op",
            "extra": "301 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 3991940.5,
            "unit": "ns/op",
            "extra": "301 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2108218,
            "unit": "B/op",
            "extra": "301 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11570,
            "unit": "allocs/op",
            "extra": "301 times\n2 procs"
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
        "date": 1797135995013,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkRead",
            "value": 56937639,
            "unit": "ns/op\t58558217 B/op\t46933 allocs/op",
            "extra": "20 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - ns/op",
            "value": 56937639,
            "unit": "ns/op",
            "extra": "20 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - B/op",
            "value": 58558217,
            "unit": "B/op",
            "extra": "20 times\n2 procs"
          },
          {
            "name": "BenchmarkRead - allocs/op",
            "value": 46933,
            "unit": "allocs/op",
            "extra": "20 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity",
            "value": 5427482.5,
            "unit": "ns/op\t2104930 B/op\t11566 allocs/op",
            "extra": "219 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - ns/op",
            "value": 5427482.5,
            "unit": "ns/op",
            "extra": "219 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - B/op",
            "value": 2104930,
            "unit": "B/op",
            "extra": "219 times\n2 procs"
          },
          {
            "name": "BenchmarkFindEntity - allocs/op",
            "value": 11566,
            "unit": "allocs/op",
            "extra": "219 times\n2 procs"
          }
        ]
      }
    ]
  }
}