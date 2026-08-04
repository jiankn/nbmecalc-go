# NBMEcalc for Go

A zero-dependency Go package for deterministic, offline educational
practice-assessment score conversion. The example uses a comprehensive NBME
input; the same planning workflow is available in the
[NBME score converter and conversion chart](https://nbmecalc.com/nbme-score-conversion).

```go
form := 30
estimate, err := nbmecalc.Convert(nbmecalc.NBME, 240, nbmecalc.Step2, &form)
```

The mappings are independent model assumptions, not official NBME, FSMB,
USMLE, UWorld, AMBOSS, or CMS conversions. Outputs must not be presented as
guarantees or used for clinical decisions.

```shell
go test ./...
```

Apache-2.0 licensed.
