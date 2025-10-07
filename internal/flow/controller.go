package flow

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"
	"github.com/es-debug/backend-academy-2024-go-template/internal/service"
)

func Init(svc *service.Service) model.Flow {
	return model.Flow{
		model.TrackCommand: model.Chain{
			0: model.Action{
				Handler: svc.Track.Start,
				Message: "Введите ссылку для отслеживания:",
			},
			1: model.Action{
				Handler: svc.Track.Tags,
				Message: "Введите тэги (опционально):",
			},
			2: model.Action{
				Handler: svc.Track.Filters,
				Message: "Настройте фильтры (опционально):",
			},
		},
	}
}
