#!/usr/bin/make -f
.PHONY:	dummy

GOCMD := $(shell command -v go 2>/dev/null)
GOLINT:= $(shell command -v revive 2>/dev/null)







tidy:	dummy
	$(RM) *~

clean:	tidy
	$(GOCMD) clean



gofumpt:	tidy
	$(GOCMD) fmt


lint:	tidy
	$(GOLINT) --formatter=stylish
