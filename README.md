# NBMEcalc for Go

A zero-dependency Go package for deterministic, offline educational
practice-assessment score conversion. It implements the `v1.1` baseline from
[NBMEcalc](https://nbmecalc.com).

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
