# global context/system prompt
- make sure code is unit testable , it is go so, make sure use interface wherever needed to make unit test work easier, write unit test and make sure 80% coverage is there.
- make code modular as posssible. 
- seggregate code into different meanigful files. 
- Write code like you have 15 years of experience. 
- consider security and performance aspect.


# Some of AI Prompts
- For streamer service use this csv file data, let's first implement this , each row is considered one telemetry entry for the time it is being read so, ignore the timestamp given and consider it as time.Now(), after 5 minutes you process another raw  for one streamer, multiple streamer can process data simultaneously from the csv each streamer will not process the raw which other streamer is processing, suppose there are 3 streamers and 1st streamer is processing 1st row, 2nd streamer is processing 2nd row, 3rd streamer is processing 3rd row, let's say 2nd streamer sent the data to custom message queue first then 1st streamer and 3rd streamer, so , in the next loop 2nd streamer will get 4th message , 1st streamer will get 5th message and 3rd streamer will get 6th message. make sure code is unit testable , use interfaces wherever possible, ensure atleast 80% code coverage, and guide me step by step how to proceed



- for a streamer , that postgresql approach you told and each streamer will have a copy of csv file, that i didn't like, file should be in one service or one place(config map maybe) and all the streamer should read it line by line, if there is only one streamer each row will get read every 5 mins and if there are multiple streamers , at a time all the streamer will fetch one entry from the csv and after 5 mins subsequent entries will get fetched , for some reason one streamer is not responding another streamer should take his entry, so, indexing based approach which you told will not work.

- Instead of kubectl apply use helm install, helm upgrade in make file, put an affinity but not hard that all streamer and collector pods are not on the same node, make postgres replica 3 in ha mode if there are 3 or more nodes. if possible earlier i told you to change apt command to zypper but if you can make all those operations in the setup can run in maybe zypper container and then take the output that would be better, no os dependency, if you are coming up with any other better solution let me know before proceeding. assume dumb person is going to run this code. go version is still old after multiple times i have told you to upgrade please use 1.25 go version. for collector deploy horizontal pod autoscaler to autoscale the collector pods automatically under high loaad max upto 10.


- use latest Helm v3.19.4. use latest protoc version v33.3. make helm binary available inside the cluster nodes,so, i can list the helmreleases. make kind cluster 1 control-plane and 3 worker nodes, so, total 4 nodes, and for postgres replica 3 in ha mode put a condition of worker nodes instead of total number of nodes. is postgres installation is happening through helm chart? if not please make it.

- implement paginated response in every api response, GET /api/v1/gpus for this api in paginated respose just add total_gpu_count in each paginated response for metrics purpose. update readme accordingly.


- create an entry for configuring batch_size for collector also to stress test things in Makefile. in troubleshooting readme mention about rollout restart if they are getting telemetry table does not exist kind of error. in memory queue limitions also you mention in the doc, what would be the behaviour.

- localhost:~/jagrut/v3/go-telemetry-service # curl 'http://localhost:8080/api/v1/gpus/GPU-b4ad303b-8791-c856-5bb1-0a4339177bea/telemetry?start_time=2026-01-14T03:11:28Z&end_time=2024-12-31T23:59:59Z'
  
  {"telemetry":[],"pagination":{"page":1,"page_size":50,"total_count":47,"total_pages":1}}
  and this kind of scenarios please send 400 bad request where start_time is gt end_time. rihgt? or you any rational to not do that let me know.
  document the behaviour that if message queue goes down it is going to start from the beginning csv file.

- what is the size of the queue by default? how many number of message it can hold without collector? can you add docker insallation also through binary? if not possible add it as a prerequisite. add unzip and make also part of prerequisite.

- make coverage is failing with below test fix that
  === RUN   TestLoadConfigIntegerEdgeCases/empty
  --- FAIL: TestLoadConfigIntegerEdgeCases (0.00s)
    --- PASS: TestLoadConfigIntegerEdgeCases/zero (0.00s)
    --- FAIL: TestLoadConfigIntegerEdgeCases/negative (0.00s)
    --- PASS: TestLoadConfigIntegerEdgeCases/large (0.00s)
    --- PASS: TestLoadConfigIntegerEdgeCases/float (0.00s)
    --- PASS: TestLoadConfigIntegerEdgeCases/empty (0.00s)
  === RUN   TestConfigComponentIDGeneration
  --- PASS: TestConfigComponentIDGeneration (0.00s)
  === RUN   TestConfigDatabaseURLDefault
  --- PASS: TestConfigDatabaseURLDefault (0.00s)
  === RUN   TestConfigCSVFilePathDefault
  --- PASS: TestConfigCSVFilePathDefault (0.00s)
  FAIL
  coverage: 93.8% of statements in ./internal/...
  FAIL    github.com/telemetry/service/test/config        0.006s


- localhost:~ # kubectl get sts -A

  NAMESPACE   NAME                             READY   AGE
  
  telemetry   telemetry-pipeline-timescaledb   3/3     85s
  localhost:~ # put sts check also after helm install/upgrade telemetry pipeline chart in makefile. start writing a system test.


- can you log the entire read message into the collector pod with all the gpu details just like streamer? it helps in debugging. during failover verify that message that got failed to write to the DB gets auto assigned.


- In Readme this section: In-Memory Message Queue Limitations
  Add 3 times failure then message is being dropped in professional way with yaml file reference. In Readme Design Decisions section include your decision for choosing gin, patroni postgres.
  refactor the code for removing legacy postgres and remove from makefile target and update readme accordingly.


- test suite fixes are working. now focus on Add comprehensive unit tests for Patroni Expand integration tests. kubectl version you are taking latest , can you fix it on the version v1.35.0  instead always taking latest.
