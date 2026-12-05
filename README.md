# 📊 SysInfo

## Usage

### Go

```
go mod tidy

go run .
```

### Build

```go
go build -o bin/sysinfo .
```

<details>
<summary>Output example</summary>

```json
{
  "cpu": {
    "modelName": "11th Gen Intel(R) Core(TM) i5-11300H @ 3.10GHz",
    "topology": {
      "physical": 4,
      "logical": 8
    },
    "usage": 1.7369727,
    "temperature": 41,
    "cores": [
      {
        "usage": [
          2,
          1
        ],
        "temperature": 36
      },
      {
        "usage": [
          3,
          6
        ],
        "temperature": 39
      },
      {
        "usage": [
          0,
          2
        ],
        "temperature": 37
      },
      {
        "usage": [
          3,
          1
        ],
        "temperature": 35
      }
    ]
  },
  "memory": {
    "total": 15.395363,
    "usage": 4.439911,
    "available": 10.955452,
    "percentage": 28.839274077370497
  },
  "disk": [
    {
      "device": "/dev/dm-0",
      "mountpoint": "/",
      "model": "INTEL SSDPEKNW512GZL",
      "vendor": "",
      "total": 299.99805,
      "usage": 173.53296,
      "percentage": 58.23708
    }
  ],
  "system": {
    "host": "IdeaPad Gaming 3 15IHU6",
    "os": "Garuda Linux, Soaring",
    "kernel": "7.3.5-zen1-1-zen"
  },
  "profile": {
    "uptime": 5290,
    "uptimeFormatted": "1h 28m",
    "bootTime": "2026-12-05T17:00:13-03:00",
    "homeDir": "/home/username",
    "username": "username",
    "name": "username"
  }
}
```

</details>

## 💡 Porpouse of this project:

- Serving a custom shell built using Quickshell and QML.