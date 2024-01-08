services=(customer order payment shipment stock supplier)

echo Regenerating docker services...

docker login gitlab.lrz.de:5005 || exit 1
wait

# TODO: Pipe output into dev/null
for s in ${services[@]}
do
    {(echo docker build -f "docker/Dockerfile.$s" -t "gitlab.lrz.de:5005/vss/semester/ob-23ss/blatt-2/blatt2-grp12/service/$s" . && docker push "gitlab.lrz.de:5005/vss/semester/ob-23ss/blatt-2/blatt2-grp12/service/$s") && echo "Done building and pushing $s" || echo "Error building or pushing $s";} &
done
{(echo docker build -f docker/Dockerfile.client -t gitlab.lrz.de:5005/vss/semester/ob-23ss/blatt-2/blatt2-grp12/service/client . && docker push gitlab.lrz.de:5005/vss/semester/ob-23ss/blatt-2/blatt2-grp12/service/client) && echo Done building and pushing client || echo Error building or pushing client;} &
wait

echo Done.