rm -rf weblog.log
rm -rf ./webadmin
git pull

git fetch origin
git reset --hard origin/main

## golang build 
go build .
