# Grafana dashboard

An example Grafana dashboard for starlink_exporter, inspired by the Starlink app.

![Starlink Grafana dashboard](starlink-screenshot.png)

## Usage

There are two versions of the same dashboard:

- [`starlink.json`](starlink.json) uses the newer Grafana v2 dashboard format.
- [`starlink.classic.json`](starlink.classic.json) uses the classic format, for Grafana versions that can't import
  `starlink.json`.

To import one, go to **Dashboards > New > Import** in Grafana, upload the file, and select your Prometheus data source.
The classic version is also on grafana.com as [dashboard 26203](https://grafana.com/grafana/dashboards/26203/), so you
can import it by entering `26203` instead.

The dashboard shows one dish at a time, selected with the **Job** dropdown. If you monitor more than one dish, give
each its own scrape job. The Location row only shows data if location access is enabled in the Starlink app.

## More dashboards

Other people have shared their dashboards in [#11](https://github.com/joshuasing/starlink_exporter/issues/11). These
are external, so they may not be up to date with the latest version of starlink_exporter.

For full monitoring setups that include Grafana, see
[Projects using starlink_exporter](../../README.md#projects-using-starlink_exporter).
