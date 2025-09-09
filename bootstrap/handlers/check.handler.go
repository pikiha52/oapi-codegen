package handlers

import "oapi-codegen/controller"

func (h *MyHandler) CheckHandler() controller.ICheckController {
	checkController := controller.NewCheckController(h.Application.Tracer)
	return checkController
}
