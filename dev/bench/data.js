window.BENCHMARK_DATA = {
  "lastUpdate": 1798733959149,
  "repoUrl": "https://github.com/VRamakrishna/cacti",
  "entries": {
    "Benchmark": [
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1796367769184,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 561,
            "range": "±3.48%",
            "unit": "ops/sec",
            "extra": "173 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 653,
            "range": "±2.25%",
            "unit": "ops/sec",
            "extra": "183 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1796367798379,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 1647,
            "range": "±3.47%",
            "unit": "ops/sec",
            "extra": "177 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1796679244156,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 1017,
            "range": "±3.83%",
            "unit": "ops/sec",
            "extra": "176 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 1255,
            "range": "±3.70%",
            "unit": "ops/sec",
            "extra": "184 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1796679665327,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 840,
            "range": "±3.27%",
            "unit": "ops/sec",
            "extra": "179 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1796952359721,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 603,
            "range": "±3.20%",
            "unit": "ops/sec",
            "extra": "176 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 687,
            "range": "±2.07%",
            "unit": "ops/sec",
            "extra": "184 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1796953137302,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 652,
            "range": "±38.93%",
            "unit": "ops/sec",
            "extra": "177 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1797310069646,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 621,
            "range": "±3.38%",
            "unit": "ops/sec",
            "extra": "173 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 701,
            "range": "±2.20%",
            "unit": "ops/sec",
            "extra": "182 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1797310278409,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 1589,
            "range": "±3.67%",
            "unit": "ops/sec",
            "extra": "178 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1797519774580,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 593,
            "range": "±3.01%",
            "unit": "ops/sec",
            "extra": "174 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 753,
            "range": "±2.35%",
            "unit": "ops/sec",
            "extra": "183 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1797520705155,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 904,
            "range": "±3.41%",
            "unit": "ops/sec",
            "extra": "181 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1797875444862,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 835,
            "range": "±3.23%",
            "unit": "ops/sec",
            "extra": "180 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1797875599733,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 998,
            "range": "±3.35%",
            "unit": "ops/sec",
            "extra": "178 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 1242,
            "range": "±4.34%",
            "unit": "ops/sec",
            "extra": "178 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1798126955839,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 604,
            "range": "±3.54%",
            "unit": "ops/sec",
            "extra": "177 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 690,
            "range": "±2.17%",
            "unit": "ops/sec",
            "extra": "181 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1798127313209,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 837,
            "range": "±3.35%",
            "unit": "ops/sec",
            "extra": "180 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1798483872611,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 561,
            "range": "±2.89%",
            "unit": "ops/sec",
            "extra": "175 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 717,
            "range": "±2.73%",
            "unit": "ops/sec",
            "extra": "184 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1798733745947,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "plugin-ledger-connector-besu_HTTP_GET_getOpenApiSpecV1",
            "value": 868,
            "range": "±3.46%",
            "unit": "ops/sec",
            "extra": "182 samples"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "rafael.belchior@tecnico.ulisboa.pt"
          },
          "committer": {
            "name": "Rafael Belchior",
            "username": "RafaelAPB",
            "email": "RafaelAPB@users.noreply.github.com"
          },
          "id": "e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc",
          "message": "docs: repair strict mkdocs build and cite whitepaper v2\n\nThe Deploy Docs (Github Pages) pipeline has failed on every main push\nsince 2026-09-14: `mkdocs build --strict` aborts with 12 warnings, and\nrun 46066094576 additionally hit a separate exit-5 failure in the SATP\nHermes docs step. The docs site (and with it the whitepaper v2 page)\nhas not published since. This change makes the strict gate pass and\nadds a citation for whitepaper v2.\n\ndocs/docs: fix the 12 strict-mode warnings.\n- cactus/contributing.md and\n  cactus/regulatory-and-industry-initiatives-reading-list.md: repoint\n  the prev/next footers to the surviving nav chain after the v1\n  whitepaper page was removed.\n- concepts/asset-exchange.md, asset-transfer.md, data-sharing.md,\n  relay.md: correct weaver relative paths (user stories and\n  images-weaver-docs are one level up).\n- index.md, use-cases.md, references/specs.md: repoint whitepaper\n  links to the v2 page in the docs tree.\n\ndocs/docs/images: restore the assets that referenced the removed\nimages symlink (theme logo and favicon, index.md logos, architecture\nand vision diagrams) as tracked files alongside the whitepaper/ dir.\n\nBUILD.md, packages/cacti-plugin-ledger-connector-canton/README.md:\nuse absolute GitHub URLs for links that resolve on GitHub but not from\nthe mkdocs pages that snippet-include these files (cactus/build.md,\ncactus/packages/cacti-plugin-ledger-connector-canton.md).\n\nREADME-cactus.md: point the whitepaper entry at v2.\n\nREADME.md, CITATION.cff: add a Citation section with the\ncacti-whitepaper-2026 @techreport entry (authors: Rafael Belchior,\nVentrakaman Ramakrishna, Sandeep Nishad, Hyperledger Cacti\nContributors; Hyperledger Foundation, 2026) and machine-readable\nCITATION.cff metadata rendering the same report via preferred-citation.\n\n.github/workflows/docs-build-check.yml: build with --strict, the same\ngate deploy_docs.yml applies before publishing, so a warning that\nfails the deploy fails on the PR first; run the check when the files\nthe docs pages snippet-include change (root, package and extension\nmarkdown), not only under docs/.\n\nVerified: mkdocs build --strict exits clean (previously 12 warnings),\nthe whitepaper config builds, and all 208 local asset references in\nthe rendered pages resolve.\n\nAddresses #4596\n\nAssisted-by: zai:glm-5.4\nSigned-off-by: Rafael Belchior <rafael.belchior@tecnico.ulisboa.pt>",
          "timestamp": "2026-11-27T21:33:28Z",
          "url": "https://github.com/VRamakrishna/cacti/commit/e9affbc8f2ac9d8f11e07263c3bad9fd09e355fc"
        },
        "date": 1798733956526,
        "tool": "benchmarkjs",
        "benches": [
          {
            "name": "cmd-api-server_HTTP_GET_getOpenApiSpecV1",
            "value": 620,
            "range": "±3.71%",
            "unit": "ops/sec",
            "extra": "177 samples"
          },
          {
            "name": "cmd-api-server_gRPC_GetOpenApiSpecV1",
            "value": 704,
            "range": "±2.17%",
            "unit": "ops/sec",
            "extra": "183 samples"
          }
        ]
      }
    ]
  }
}