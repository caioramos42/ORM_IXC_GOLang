package main

import (
	"fmt"
	"strconv"
)

func main() {
	url := "qualquerCoisa"
	token := "qualquer coisa"
	manager := Manager(url, token)
	var response MotivoDeInclusaoModel = Select(MotivoDeInclusaoContext(manager)).Where(MotivoDeInclusaoModel.id.Equals(1)).Execute()
	var response MotivoDeInclusaoModel = Select(MotivoDeInclusaoContext(manager)).Where(MotivoDeInclusaoModel.id.Like("dsdas")).Execute()
	var response MotivoDeInclusaoModel = Select(MotivoDeInclusaoContext(manager)).Where(MotivoDeInclusaoModel.id.In(1)).Execute()
}


