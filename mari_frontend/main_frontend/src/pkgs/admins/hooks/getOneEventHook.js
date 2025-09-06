import { useState,useEffect } from "react"

export const useGetOneUserEventHook = (pickUserId,userEvents) => {
  const [ userEvent,setUserEvent ] = useState("")
  useEffect(() => {
    userEvents.forEach(element => {
      if (element["user_id"] === pickUserId) {
        setUserEvent(element["type"])
      }
    });
  },[pickUserId,userEvents])

  return {userEvent}
}