### 1、预装Gcc docker环境  还有docker-compose


### 2、启动项目所依赖的环境  根据实际情况配置是否需要国内代理

```
docker engine 配置 

{
  "builder": {
    "gc": {
      "defaultKeepStorage": "20GB",
      "enabled": true
    }
  },
  "experimental": false,
  "features": {
    "buildkit": true
  },
  "registry-mirrors": [
    "https://do.nark.eu.org",
    "https://dc.j8.work",
    "https://docker.m.daocloud.io",
    "https://dockerproxy.com",
    "https://docker.mirrors.ustc.edu.cn",
    "https://docker.nju.edu.cn"
  ]
}


#### 步骤3：时序数据库集群
$ docker-compose -f docker-compose-tdengine.yml up -d

#### 步骤4：etcd集群注册中心
$ docker-compose -f docker-compose-etcd.yml up -d

#### 步骤11：泰无忧产品部署
$ docker-compose  up -d


#### 步骤11：部署m7s/v3视频流服务器   

#### 方式一: Linux系统服务启动(推荐部署)
将hosts 文件内容 添加到系统中/etc/hosts文件中
将m7s中 m7s.service 放到 /lib/systemd/system中
# 将m7s.service服务设置到linux自启动服务（开机自己启动）
执行命令 systemctl enable m7s.service
# 启动m7s服务
执行命令 systemctl start m7s.service

# 将m7s 服务删除
执行命令 systemctl disable m7s.service

#### 方式二: 容器部署
$ docker-compose -f docker-compose-m7s.yml up -d 

#### 方式三: win部署
将hosts 文件内容 添加到系统中C:\Windows\System32\drivers\etc\hosts文件中
双击运行m7s.exe  

#### 步骤12：如果需要本地语音合成人工只能功能
$ docker-compose -f docker-compose-paddlespeech.yml up -d 


#### 最后步骤
修改monitor-api.yaml配置文件VideoPath中的m7s改成服务器IP地址 后 重启golang容器服务  容器部署忽略这步


----------------------------------------------------------------
下面为管理平台现场部署请忽略

####  产品管理端
$ docker-compose -f docker-compose-admin.yml up -d

####  代理商管理端
$ docker-compose -f docker-compose-agent.yml up -d

####  健康管理分数计算
$ docker-compose -f docker-compose-assethealth.yml up -d


网页输入127.0.0.1 或者本机ip  登录泰无忧平台