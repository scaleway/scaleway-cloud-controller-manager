# Scaleway LoadBalancer Annotations

For Scaleway LoadBalancers annotations are prefixed with `service.beta.kubernetes.io/`. For example:

```yaml
kind: Service
apiVersion: v1
metadata:
  name: nginx-service
  annotations:
    service.beta.kubernetes.io/scw-loadbalancer-forward-port-algorithm: "roundrobin"
    service.beta.kubernetes.io/scw-loadbalancer-health-check-delay: "10s"
spec:
  ...
```

## Load balancer properties

The list of supported annotations is available below. The Scaleway Load Balancer
[API documentation](https://www.scaleway.com/en/developers/api/load-balancer/zoned-api/) can help
you understand what each annotation changes, but not all API fields are necessarily exposed as
an annotation here.

Note:
- If an invalid mode is passed in the annotation, the service will throw an error.
 If an annotation is not specified, the cloud controller manager will apply default configuration.

### `service.beta.kubernetes.io/scw-loadbalancer-id`
This annotation is the ID of the loadbalancer to use. It is populated by the CCM with the new LB ID if the annotation does not exist.
It has the form `<zone>/<lb-id>`.

### `service.beta.kubernetes.io/scw-loadbalancer-forward-port-algorithm`
This is the annotation to choose the load balancing algorithm.
The default value is `roundrobin` and the possible values are `roundrobin`, `leastconn` and `first`.

### `service.beta.kubernetes.io/scw-loadbalancer-sticky-sessions`
This is the annotation to enable cookie-based session persistence.
The default value is `none` and the possible values are `none`, `cookie`, or `table`.
NB: If the value `cookie` is used, the annotation `service.beta.kubernetes.io/scw-loadbalancer-sticky-sessions-cookie-name` must be set.

### `service.beta.kubernetes.io/scw-loadbalancer-sticky-sessions-cookie-name`
This is the annotation for the cookie name for sticky sessions.
NB: must be set if `service.beta.kubernetes.io/scw-loadbalancer-sticky-sessions` is set to `cookie`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-type`
This is the type of health check used.
The default value is `tcp` and the possible values are `tcp`, `http`, `https`, `mysql`, `pgsql`, `redis` or `ldap`.
It is possible to set the type per port, like `80:http;443,8443:https`.
NB: depending on the type, some other annotations are required, see below.

### `service.beta.kubernetes.io/scw-loadbalancer-zone`
This is the annotation to select the zone to create the load balancer in.  
The default is the first zone of the cluster's region.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-delay`
This is the annotation to set the time between two consecutive health checks.
The default value is `5s`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-send-proxy`
This is the annotation to control if proxy protocol should be activated for the health check.
The default value is `false`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-transient-check-delay`
This is the annotation to set the time between two consecutive health checks in a transient state (going UP or DOWN).
The default value is `0.5s`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-timeout`
This is the annotation to set the additional check timeout, after the connection has been already established.
The default value is `5s`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-max-retries`
This is the annotation to set the number of consecutive unsuccessful health checks, after which the server will be considered dead.
The default value is `5`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-http-uri`
This is the annotation to set the URI that is used by the `http` health check.
It is possible to set the uri per port, like `80:/;443,8443:mydomain.tld/healthz`.
NB: Required when setting service.beta.kubernetes.io/scw-loadbalancer-health-check-type to `http` or `https`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-http-method`
This is the annotation to set the HTTP method used by the `http` health check.
It is possible to set the method per port, like `80:GET;443,8443:POST`.
NB: Required when setting service.beta.kubernetes.io/scw-loadbalancer-health-check-type to `http` or `https`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-http-code`
This is the annotation to set the HTTP code that the `http` health check will be matching against.
It is possible to set the code per port, like `80:404;443,8443:204`.
NB: Required when setting service.beta.kubernetes.io/scw-loadbalancer-health-check-type to `http` or `https`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-mysql-user`
This is the annotation to set the MySQL user used to check the MySQL connection when using the `mysql` health check,
It is possible to set the user per port, like `1234:root;3306,3307:mysql`.
NB: Required when setting service.beta.kubernetes.io/scw-loadbalancer-health-check-type to `mysql`.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-pgsql-user`
This is the annotation to set the PgSQL user used to check the PgSQL connection when using the `pgsql` health check.
It is possible to set the user per port, like `1234:root;3306,3307:mysql`.
NB: Required when setting service.beta.kubernetes.io/scw-loadbalancer-health-check-type to `pgsql`.

### `service.beta.kubernetes.io/scw-loadbalancer-send-proxy-v2`
**This field is DEPRECATED**, use `service.beta.kubernetes.io/scw-loadbalancer-proxy-protocol-v2` instead.  
This is the annotation that enables PROXY protocol version 2 (must be supported by backend servers)  
The default value is "false" and the possible values are "false" or "true" or a comma delimited list of the service port
on which to apply the proxy protocol (for instance "80,443").

### `service.beta.kubernetes.io/scw-loadbalancer-proxy-protocol-v1`
This is the annotation that can enable the PROXY protocol V1.
The possible values are `false`, `true` or `*` for all ports or a comma delimited list of the service port (for instance `80,443`).

### `service.beta.kubernetes.io/scw-loadbalancer-proxy-protocol-v2`
This is the annotation that can enable the PROXY protocol V2.
The possible values are `false`, `true` or `*` for all ports or a comma delimited list of the service port (for instance `80,443`).

### `service.beta.kubernetes.io/scw-loadbalancer-type`
This is the annotation to set the load balancer offer type.
If unset, the type set by the `LB_DEFAULT_TYPE` environment variable is used, see the
[configuration reference](configuration.md#lb_default_type).

### `service.beta.kubernetes.io/scw-loadbalancer-connection-rate-limit`
This is the annotation to set the incoming connection rate limit per second.
Set to 0 to disable the rate limit.

### `service.beta.kubernetes.io/scw-loadbalancer-enable-access-logs`
This is the annotation to enable access logs for the load balancer.
The default value is `false`. The possible values are `false` or `true`.

### `service.beta.kubernetes.io/scw-loadbalancer-enable-http3`
This is the annotation to enable HTTP/3 protocol for the load balancer.
The default value is `false`. The possible values are `false` or `true`.

### `service.beta.kubernetes.io/scw-loadbalancer-ssl-compatibility-level`
This is the annotation to set the minimal SSL version supported on the client side.
The default value is `ssl_compatibility_level_intermediate`.
The possible values are `ssl_compatibility_level_intermediate`, `ssl_compatibility_level_modern`, and `ssl_compatibility_level_old`.

### `service.beta.kubernetes.io/scw-loadbalancer-timeout-client`
This is the annotation to set the maximum client connection inactivity time.
The default value is `10m`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-timeout-server`
This is the annotation to set the maximum server connection inactivity time.
The default value is `10s`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-timeout-connect`
This is the annotation to set the maximum initial server connection establishment time.
The default value is `10m`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-timeout-tunnel`
This is the annotation to set the maximum tunnel inactivity time.
The default value is `10m`. The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-timeout-queue`
This is the annotation to set the maximum time for a request to be left pending in queue when max_connections is reached.
The duration are go's time.Duration (ex: `1s`, `2m`, `4h`, ...).

### `service.beta.kubernetes.io/scw-loadbalancer-on-marked-down-action`
This is the annotation that modifes what occurs when a backend server is marked down.
The default value is `on_marked_down_action_none` and the possible values are `on_marked_down_action_none` and `shutdown_sessions`.

### `service.beta.kubernetes.io/scw-loadbalancer-force-internal-ip`
**This field is DEPRECATED**. This annotation is deprecated and will be removed in a future release.
It used to make the CCM use internal IPs instead of public ones for Public only clusters.

### `service.beta.kubernetes.io/scw-loadbalancer-use-hostname`
This is the annotation that force the use of the LB hostname instead of the public IP.
This is useful when it is needed to not bypass the LoadBalacer for traffic coming from the cluster.

### `service.beta.kubernetes.io/scw-loadbalancer-protocol-http`
This is the annotation to set the forward protocol of the LB to HTTP.
The possible values are `false`, `true` or `*` for all ports or a comma delimited list of the service port (for instance `80,443`).
NB: forwarding HTTPS traffic with HTTP protocol enabled will work only if using a certificate, and the LB will send HTTP traffic to the backend.

### `service.beta.kubernetes.io/scw-loadbalancer-http-backend-tls`
This is the annotation to enable tls towards the backend when using http forward protocol
Default to `false`. The possible values are `false`, `true` or `*` for all ports or a comma delimited list of the service port (for instance `80,443`)

### `service.beta.kubernetes.io/scw-loadbalancer-http-backend-tls-skip-verify`
This is the annotation to skip tls verification on backends when using http forward protocol with TLS enabled
The possible values are `false`, `true` or `*` for all ports or a comma delimited list of the service port (for instance `80,443`)

### `service.beta.kubernetes.io/scw-loadbalancer-certificate-ids`
This is the annotation to choose the the certificate IDs to associate with this LoadBalancer.
The possible format are:
 - `<certificate-id>`: will use this certificate for all frontends
 - `<certificate-id>,<certificate-id>` will use these certificates for all frontends
 - `<port1>:<certificate1-id>,<certificate2-id>;<port2>,<port3>:<certificate3-id>` will use certificate 1 and 2 for frontend with port port1 and certificate3 for frontend with port port2 and port3

### `service.beta.kubernetes.io/scw-loadbalancer-target-node-labels`
This is the annotation to target nodes with specific label(s).  
Expected format: `"Key1=Val1,Key2=Val2"`

### `service.beta.kubernetes.io/scw-loadbalancer-redispatch-attempt-count`
This is the annotation to activate redispatch on another backend server in case of failure
The default value is 0, which disable the redispatch. Only a value of 0 or 1 are allowed.

### `service.beta.kubernetes.io/scw-loadbalancer-max-connections`
This is the annotation to configure the number of connections.

### `service.beta.kubernetes.io/scw-loadbalancer-max-retries`
This is the annotation to configure the number of retry on connection failure
The default value is 3.

### `service.beta.kubernetes.io/scw-loadbalancer-failover-host`
This is the annotation to specify the Scaleway Object Storage bucket website to be served as failover if all backend servers are down, e.g. failover-website.s3-website.fr-par.scw.cloud.

### `service.beta.kubernetes.io/scw-loadbalancer-private`
This is the annotation to configure the LB to be private or public
The LB will be public if unset or false.

### `service.beta.kubernetes.io/scw-loadbalancer-externally-managed`
When set to `true`, this annotation makes the following changes in behavior:
* Won't create/delete the LB.
* Ignores the global configurations (such as size, private mode, IPs).
* Won't detach private networks attached to the LB.
* won't manage extra frontends and backends not starting with the service id.
* Will refuse to manage a LB with a name starting with the cluster id.

This annotation requires `service.beta.kubernetes.io/scw-loadbalancer-id` to be set to a valid existing LB.
> Please note that this annotation is experimental and may not be supported.

### `service.beta.kubernetes.io/scw-loadbalancer-ip-ids`

This is the annotation to statically set the IPs of the loadbalancer.
It is possible to provide a single IP ID, or a comma delimited list of IP IDs.
You can provide at most one IPv4 and one IPv6. You must set at least one IPv4.
This annotation takes priority over the deprecated spec.loadBalancerIP field.
Changing the IPs will result in the re-creation of the LB.
The possible formats are:
- `<ip-id>`: will attach a single IP to the LB.
- `<ip-id>,<ip-id>`: will attach the two IPs to the LB.

### `service.beta.kubernetes.io/scw-loadbalancer-flexible-ip-types`

This is the annotation to choose which flexible IP(s) to book when the LB is created.
It is a comma delimited list of IP types. The default value is `ipv4` and the possible
values are `ipv4` or `ipv4,ipv6`.
A flexible IPv4 is always required, an IPv6-only LB is not supported.
This annotation is only taken into account at LB creation, and has no effect on an
already existing LB. It is ignored if `service.beta.kubernetes.io/scw-loadbalancer-ip-ids`
is set, since in that case the provided IP(s) are used instead of booking new ones.

### `service.beta.kubernetes.io/scw-loadbalancer-private-ip-ids`

This is the annotation to statically set the private IPs of the loadbalancer.
It is possible to provide a single IPAM IP ID, or a comma delimited list of IPAM IP IDs.
Each IPAM IP ID will automatically be assigned to the appropriate Private Network attachment.
Please note that there can be at most one IP address (IPv4 or IPv6) per Private Network.
Changing the IPs will result in the re-creation of the Private Network attachments.
The possible formats are:
- `<ip-id>`: will attach a single IP to the LB.
- `<ip-id>,<ip-id>`: will attach the two IPs to the LB.

### `service.beta.kubernetes.io/scw-loadbalancer-ip-mode`

This is the annotation to manually set the `.status.loadBalancer.ingress.ipMode` field of the service.
The accepted values are "Proxy" and "VIP". Please refer to this article for more information about IPMode:
<https://kubernetes.io/blog/2023/12/18/kubernetes-1-29-feature-loadbalancer-ip-mode-alpha/>.
When proxy-protocol is enabled on ALL the ports of the service, the ipMode
is automatically set to "Proxy". You can use this annotation to override this.

### `service.beta.kubernetes.io/scw-loadbalancer-pn-ids`

This is the annotation to configure the Private Networks
that will be attached to the load balancer. It is possible to provide a single
Private Network ID, or a comma delimited list of Private Network IDs.
If this annotation is not set or empty, the load balancer will be attached
to the Private Network specified in the `PN_ID` environment variable, see the
[configuration reference](configuration.md#pn_id).
This annotation is ignored when `service.beta.kubernetes.io/scw-loadbalancer-externally-managed` is enabled.

The possible formats are:
- `<pn-id>`: will attach a single Private Network to the LB.
- `<pn-id>,<pn-id>`: will attach the two Private Networks to the LB.

### `service.beta.kubernetes.io/scw-loadbalancer-health-check-from-service`

This is the annotation to configure the load balancer backend to use the service's `healthCheckNodePort` for health checks.
When enabled for a port, the health check will use the `healthCheckNodePort` from the service specification instead of the regular `NodePort`.
This is particularly useful when the service has `externalTrafficPolicy: Local`, which automatically allocates a `healthCheckNodePort` for health checking.
The possible values are `false`, `true` or `*` for all ports or a comma delimited list of the service ports (for instance `80,443`).

**Important:** When this annotation is enabled, the health check configuration is overridden with the following settings:
- **Protocol:** HTTP
- **Method:** GET
- **URI:** `/healthz`
- **Expected Code:** 200

This configuration is specifically designed to work with Kubernetes' standard health check endpoint. All other health check type annotations (such as `service.beta.kubernetes.io/scw-loadbalancer-health-check-type`, `service.beta.kubernetes.io/scw-loadbalancer-health-check-http-uri`, etc.) are ignored for the ports where this annotation is enabled.

### `service.beta.kubernetes.io/scw-loadbalancer-acl-match-ips-edge-services`

This is the annotation to allow the Scaleway Edge Services IPs through the load balancer ACLs (ACL match `ips_edge_services`). The possible values are `false` (default) or `true`.

When enabled, an `allow` rule matching the Edge Services IPs (`match.ips-edge-services`) is added. This works with or without `spec.loadBalancerSourceRanges`: if source ranges are set, their IPs (and the nodes' IPs) are allowed by rules placed before the Edge Services rule.

**Important:** the load balancer is no longer reachable from any source other than Edge Services, the nodes and the configured source ranges.
