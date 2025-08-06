#!/bin/bash

arr=`pgrep -x api-new`

for pid in $arr
do
  kill $pid
done

if [ -f "api" ]; then
  chmod +x api
  mv -f api api-new
fi

if [ -f "api-new" ]; then
  nohup ./api-new  >> logs/log 2>&1 &
  echo "success:starting.....!"
else
  echo "fail:no find api-new go file!!!"
fi
