package main

import (
	"fmt"
	"strconv"
)

func main() {
	url := "qualquerCoisa"
	token := "qualquer coisa"
	manager := Manager(url, token)
	ctx := MotivoDeInclusaoContext(manager)
	var response MotivoDeInclusaoModel = Select(ctx).Where(ctx.id.Equals(1)).Execute()
	var response MotivoDeInclusaoModel = Select(MotivoDeInclusaoContext(manager)).Where(MotivoDeInclusaoModel.id.Like("dsdas")).Execute()
	var response MotivoDeInclusaoModel = Select(MotivoDeInclusaoContext(manager)).Where(MotivoDeInclusaoModel.id.In(1)).Execute()
}


