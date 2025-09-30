package model

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

/*
CommandFlow (starting a specific script (flow) for manipulating an object, is a command)
		  |
		  Usecase (actions that can be performed on an object)
				|
				Chain (algorithm, sequence of steps to implement an action and obtain some result)
					|
					Step (certain, specific step, action)


An example of how the described flow looks like with one use case and one step:
{
   "profile":{
      "create":{
         "0":{
            "handler": HandlerFunc(),
            "message":"Click the button below to create a profile",
            "buttons":[
               {
                  "name":"Create profile",
                  "callback_data":{
                     "cmd_key":"profile",
                     "case":"create",
                     "step":0,
                     "payload":""
                  }
               }
            ]
         }
      }
   }
}
*/

type (
	Flow    map[CommandKey]Usecase
	Usecase map[Case]Chain
	Case    string
	Chain   map[Step]Action
	Step    int
	Action  struct {
		Handler HandlerFunc
		Text    string
	}
	HandlerFunc func(*UpdateLocal) (tgbotapi.Chattable, error)
)

func BuildBotMessage(chatID int64, msg string) tgbotapi.MessageConfig {
	return tgbotapi.NewMessage(chatID, msg)
}
